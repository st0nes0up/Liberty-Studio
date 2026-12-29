// Called once on the primary side, after gesture recognition.
typedef unsigned char u8;
typedef unsigned int u32;
struct pair { u32 muted, pending, last_mode, active, generation, toggles; };
enum { STOCK, MUTED, UNMUTED, ANC_ON, TRANSPARENT, ANC_OFF, UNKNOWN, LOW };
enum { LEFT_KEY=4, RIGHT_KEY=8, HOLD=6, SINGLE=8, DOUBLE=9, TRIPLE=10 };

// Bluetooth button table. Double-tap upper nibbles store prompt and mute choices.
// Both solo and paired double taps use the lower assignment on this firmware.
static const volatile u8 *const buttons=(void*)0x20097240;
static u32 voice_style(void){return buttons[5]>>4;}
static u32 route(struct pair *p, u32 side, u32 event, u32 status) {
    if (!p->active) return 3;
    if (side!=LEFT_KEY && side!=RIGHT_KEY) return STOCK;
    // Keep every stock branch which already issues a call command.
    // 6 and 18 reach normal dispatch. 8 and 9 ignore a double press.
    // A hands-free audio stream can suppress ordinary media gestures.
    // Dispatch only configured play/pause where stock ignores a single tap.
    if (event==SINGLE && (status==8 || status==9) &&
            (buttons[side==LEFT_KEY?1:3]&15)==6) {
        ((void(*)(u32))0x0c120b6du)(6);
        return 4;
    }
    if (event==DOUBLE && (status==6 || status==8 || status==9 || status==18)) {
        u32 left=side==LEFT_KEY;
        u32 action=buttons[left?5:7]&15;
        if(action!=(left?2u:3u)) {
            if((status==6 || status==18) && action<=6)
                ((void(*)(u32))0x0c120b6du)(action);
            return 4;
        }
        if (p->toggles==0xffffffffu) return 3;
        p->toggles++;
        if ((buttons[7]>>4)==4 && (buttons[5]&15)==2 && (buttons[7]&15)==3)
            p->muted=left;
        else p->muted ^= 1;
        p->pending = p->muted ? MUTED : UNMUTED;
        return 1;
    }
    if (side==LEFT_KEY && event==HOLD && (buttons[9]&15)==4 && (status==6 || status==18)) return 2;
    return STOCK;
}
// Confirm only the latest transition at a frame boundary.
u32 confirm(struct pair *p, u32 accepted, u32 generation, u32 toggles) {
    if (!accepted || !p->active || p->generation!=generation || p->toggles!=toggles) return 0;
    u32 id=p->pending;
    p->pending=0;
    return id;
}
// Use a private zero buffer for the encoder; leave capture and ANC buffers intact.
const u8 *select_pcm(struct pair *p, const u8 *input, u32 bytes, u8 *scratch) {
    if (p->active && !p->muted) return input;
    if (!bytes || bytes>960 || (bytes & 1)) return 0;
    for (u32 i=0;i<bytes;i++) scratch[i]=0;
    return scratch;
}
u32 mode_changed(struct pair *p,u32 mode) {
    if (mode>2 || p->last_mode==mode) return 0;
    p->last_mode=mode;
    return ANC_ON+mode;
}
u32 charge(u32 l, u32 r) {
    u32 lower=l<r?l:r;
    return lower<=5 ? LOW+lower : UNKNOWN;
}

typedef void (*Dispatch)(u32,u32);
typedef u32 (*Encode)(u8*,u32,const u8*,u32);
u32 key_entry(struct pair *p, u32 side, u32 event, u32 status) {
    u32 what=route(p,side,event,status);
    if (what==STOCK) ((Dispatch)0x0c120d01u)(side,event);
    return what;
}

// Serialized control-thread model. The mixer must finish queued frames before
// publishing the handoff. The transport must provide a fresh session per boot.
struct snapshot { u32 generation, muted, pending, last_mode; };
u32 yield_primary(struct pair *p, struct snapshot *out) {
    if (!p->active || p->generation==0xffffffffu) return 0;
    p->active=0;
    out->generation=++p->generation;
    out->muted=p->muted;
    out->pending=p->pending;
    out->last_mode=p->last_mode;
    p->pending=0;
    return 1;
}
u32 take_primary(struct pair *p, const struct snapshot *in) {
    if (p->active || in->generation<=p->generation || in->muted>1 ||
        (in->pending && in->pending!=(in->muted?MUTED:UNMUTED))) return 0;
    p->generation=in->generation;
    p->muted=in->muted;
    p->last_mode=in->last_mode;
    p->pending=in->pending;
    p->toggles=0;
    p->active=1;
    return 1;
}

typedef u32 (*Status)(void);
static struct pair *current;
volatile u32 event_result;
volatile u32 battery_result;
u32 battery_prompt(void);
static const u8 silence[960]={0};
static u8 *scratch_pcm;
void bind_context(struct pair *p,u8 *scratch) {
    current=p;
    scratch_pcm=scratch;
}
static struct pair initial;
static volatile u8 awaiting;
// Per HFP slot. 0 = unknown, 16 = independently muted by the host.
static volatile u8 gain[2];
typedef unsigned char *(*Device)(u32);
typedef u32 (*AtSend)(void *,const char *);
static u8 *channel(u32 i) {
    u8 *dev=((Device)0x0c0aad3du)(i);
    return *(u8 * volatile *)(dev+0xa4);
}
void host_gain(u8 *ch,u32 level) {
    for(u32 i=0;i<2;++i) if(channel(i)==ch) {
        if(level>0 && level<=15)gain[i]=level;
        else if(level==0 && (!current || !current->muted))gain[i]=16;
    }
}
static void notify_mic(u32 state) {
    if(state!=MUTED && state!=UNMUTED) return;
    u8 *selected=0;
    u32 slot=0;
    for(u32 i=0;i<2;++i) {
        u8 *ch=channel(i);
        if(!ch || (ch[0xec]!=6 && ch[0xec]!=7))continue;
        if(selected)return;
        selected=ch;slot=i;
    }
    if(!selected)return;
    u32 g=gain[slot];
    if(state==UNMUTED && g==16)return;
    // 8 is a midrange fallback only for a host which supplied no gain.
    u32 level=state==MUTED?0:(g>=1 && g<=15?g:8);
    char cmd[11]="AT+VGM=0\r";
    if(level>9){cmd[7]='1';cmd[8]='0'+level-10;cmd[9]='\r';}
    else cmd[7]='0'+level;
    ((AtSend)0x0c0f13c9u)(selected,cmd);
}
// Preserve the stock speaker report and its return value. Never unmute on connect.
u32 connected(u8 *ch,u32 volume) {
    for(u32 i=0;i<2;++i) if(channel(i)==ch) gain[i]=0;
    u32 rc=((u32(*)(u8*,u32))0x0c0f1391u)(ch,volume);
    if(current && current->muted && current->active && !awaiting)notify_mic(MUTED);
    return rc;
}
static void speak(u32 index) {
    notify_mic(index);
    static const u8 prompts[]={0,64,65,4,6,5,66,67,68,69,70,71,72};
    if((index==1 || index==2) && (voice_style()==5 || voice_style()==6))return;
    if(index && index<sizeof(prompts))
        ((Dispatch)0x0c0f74c1u)(prompts[index],0);
}
static void sync_request(void);
u32 ui_event(u32 side,u32 event) {
    if(current==&initial && awaiting && event==DOUBLE) return 3;
    event_result=key_entry(current,side,event,((Status)0x0c0a8345u)());
    battery_result=(event_result==2)?battery_prompt():0;
    if(current==&initial) {
        if(event_result==1) {
            if (((Status)0x0c080fa9u)()) sync_request();
            else speak(confirm(current,1,current->generation,current->toggles));
        }
        if(event_result==2) ((Dispatch)0x0c0f74c1u)(73,0);
    }
    return event_result;
}
static u32 encode_checked(u8 *out,u32 capacity,const u8 *in,u32 n,u32 wide) {
    if (!current || !scratch_pcm || !in || !out || !n || n>960 ||
        n%(wide?240:120) || capacity!=(wide?n/4:n)) return ~0u;
    const u8 *samples=scratch_pcm==silence ? ((current->active && !current->muted && !current->pending && !awaiting)?in:silence) : select_pcm(current,in,n,scratch_pcm);
    Encode original=(Encode)(wide?0x0c1061e1u:0x0c106681u);
    return original(out,capacity,samples,n);
}
u32 msbc(u8 *out,u32 capacity,const u8 *in,u32 n) {return encode_checked(out,capacity,in,n,1);}
u32 cvsd(u8 *out,u32 capacity,const u8 *in,u32 n) {return encode_checked(out,capacity,in,n,0);}

// Same readers as the A3947 TWS battery query at image offset 0x10d210.
u32 battery_prompt(void) {
    u8 local=((Status)0x0c101bddu)();
    u8 peer=255;
    if (((Status)0x0c080fa9u)()) peer=((Status)0x0c11f939u)();
    return charge(local,peer);
}
u32 next_mode(void) {
    return ((Status)0x0c120e61u)();
}
u32 confirmed_mode_prompt(void) {
    return mode_changed(current,*(volatile const u8 *)0x200227e0u);
}

// Startup state for the primary and peer control handlers.
void boot_controls(void) {
    gain[0]=gain[1]=0;
    initial=(struct pair){0,0,255,1,1,0};
    current=&initial;
    scratch_pcm=(u8 *)silence;
    awaiting=0;
    event_result=0;
    battery_result=0;
}

typedef void (*StockLookup)(u32,const u8 **,u32 *);
extern const u8 clips[],clips_end[],bright[],bright_end[];
struct item {u32 id,offset,size;};
#include "report.inc"
void lookup_voice(u32 id,const u8 **data,u32 *size) {
    u32 style=voice_style();
    const u8 *bank=(style==4 || style==6)?bright:clips;
    const struct item *items=(const struct item *)(bank+12);
    u32 count=((const u32 *)bank)[2],total=bank==bright?bright_end-bright:clips_end-clips;
    if(count==15 && id==73){announce(bank,data,size);return;}
    if(count==15) for(u32 i=0;i<count;i++) {
        struct item v=items[i];
        if(v.id==id && v.offset>=16+12*count && v.offset<=total && v.size<=total-v.offset){
            *data=bank+v.offset;
            *size=v.size;
            return;
        }
    }
    ((StockLookup)0x0c0f6c05u)(id,data,size);
}

// Prototype extension of the two-bud application message channel.
// Both peers must implement this extension. Ordinary messages retain stock handling.
typedef void (*Send)(u32,const u8 *,u32);
typedef void (*Reply)(u32,u32,const u8 *,u32);
enum { EXTENSION=0x87, REQUEST=0x51, APPLIED=0x41 };
static void pack_update(u8 *p,u8 type,u32 seq,u32 mute) {
    p[0]=EXTENSION;p[1]='L';p[2]='4';p[3]=type;p[4]=mute;
    for(u32 i=0;i<4;i++) p[5+i]=(u8)(seq>>(8*i));
}
static u32 sequence(const u8 *p) {
    u32 result=0;
    for(u32 i=0;i<4;i++) result|=(u32)p[5+i]<<(8*i);
    return result;
}
static u32 ours(const u8 *p,u32 n) {
    return n==9 && p && p[0]==EXTENSION && p[1]=='L' && p[2]=='4';
}
static void sync_request(void) {
    u8 request[9];
    pack_update(request,REQUEST,current->toggles,current->muted);
    ((Send)0x0c090fd1u)(EXTENSION,request+1,8);
}
void peer_received(u32 token,const u8 *p,u32 n) {
    if (!ours(p,n)) { ((Send)0x0c08f509u)(token,p,n); return; }
    u32 seq=sequence(p);
    if (current && p[3]==0x52 && p[4]<=1) {
        u8 response[13];
        u32 mute=current->muted || current->pending || current->toggles!=seq || p[4];
        if(mute) current->muted=1;
        if(seq>current->toggles) current->toggles=seq;
        current->pending=0;
        pack_update(response,0x42,seq,mute);
        for(u32 i=0;i<4;i++) response[9+i]=(u8)(current->toggles>>(i*8));
        ((Reply)0x0c087fd5u)(0x8117,token,response,sizeof(response));
        return;
    }
    if (!current || p[3]!=REQUEST || p[4]>1 || !seq || seq<current->toggles) return;
    if (seq==current->toggles && current->muted!=p[4]) return;
    if (seq>current->toggles) {
        current->muted=p[4];
        current->toggles=seq;
        current->pending=0;
    }
    u8 response[9];
    pack_update(response,APPLIED,seq,current->muted);
    ((Reply)0x0c087fd5u)(0x8117,token,response,sizeof(response));
}
void peer_ack(u32 token,const u8 *p,u32 n) {
    if(n==13 && ours(p,9) && p[3]==0x42) {
        if(current && awaiting && sequence(p)==current->toggles && p[4]<=1) {
            u32 back=sequence(p+4);
            if(back<current->toggles) return;
            current->muted=current->muted || p[4] || back!=current->toggles;
            current->toggles=back;
            awaiting=0;
            if(current->muted)notify_mic(MUTED);
        }
        return;
    }
    if (!ours(p,n)) { ((Send)0x0c08f34du)(token,p,n); return; }
    if (!current || p[3]!=APPLIED || p[4]!=current->muted || sequence(p)!=current->toggles) return;
    speak(confirm(current,1,current->generation,current->toggles));
}
void peer_timeout(u32 token,const u8 *p,u32 n) {
    if (!ours(p,n)) { ((Send)0x0c08f44du)(token,p,n); return; }
    if (current && sequence(p)==current->toggles && (current->pending || awaiting)) {
        current->muted=1;
        awaiting=0;
        current->pending=0;
    }
}

u32 role_complete(void) {
    u32 role=((Status)0x0c0857e5u)();
    if (current && role==0) {
        awaiting=1;
        if(current->pending) current->muted=1;
        current->pending=0;
        u8 request[9];
        pack_update(request,0x52,current->toggles,current->muted);
        ((Send)0x0c090fd1u)(EXTENSION,request+1,8);
    }
    return role;
}
