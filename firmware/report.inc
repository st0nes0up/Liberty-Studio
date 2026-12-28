// Snapshot when the queued prompt starts on each bud. Values index the seven
// speech clips from "unavailable" through "100 percent" in the selected bank.
typedef u32 (*ConvertLevel)(u32);
typedef u32 (*Enqueue)(void*,const u8*,u32);
static volatile u32 report;
static u32 level(u32 raw) {
    return raw>9 ? 5 : 6+((ConvertLevel)0x0c11b851u)(raw);
}
static u32 snapshot(void) {
    u32 here=level((u8)((Status)0x0c101bddu)());
    u32 other=((Status)0x0c080fa9u)()?level((u8)((Status)0x0c11f939u)()):5;
    u32 right=((Status)0x0c077155u)();
    u32 box=level((u8)((Status)0x0c12501du)());
    return (right?other:here) | ((right?here:other)<<8) | (box<<16);
}
static u32 part(u32 i,u32 snap) {
    return i&1 ? (snap>>(8*(i/2)))&255 : 12+i/2;
}
static void announce(const u8 *bank,const u8 **data,u32 *size) {
    const struct item *items=(const struct item *)(bank+12);
    u32 snap=snapshot(),bytes=0;
    for(u32 i=0;i<6;i++) bytes+=items[part(i,snap)].size;
    report=snap;
    *data=bank+items[12].offset;
    *size=bytes;
}
// The normal decoder requests slices of the compressed prompt. Feed the
// same number of bytes via its existing FIFO even across a phrase boundary.
u32 fill_prompt(void *queue,const u8 *src,u32 n) {
    Enqueue send=(Enqueue)0x0c12f489u;
    u32 off=*(volatile const u32*)0x20069ac8u;
    u32 origin=(u32)src-off;
    const u8 *bank=clips;
    const struct item *items=(const struct item *)(bank+12);
    if(origin!=(u32)bank+items[12].offset){
        bank=bright;
        items=(const struct item *)(bank+12);
        if(origin!=(u32)bank+items[12].offset)return send(queue,src,n);
    }
    u32 snap=report;
    if(!snap)return send(queue,src,n);
    for(u32 i=0;i<6 && n;i++){
        struct item v=items[part(i,snap)];
        if(off>=v.size){off-=v.size;continue;}
        u32 amount=v.size-off;
        if(amount>n)amount=n;
        send(queue,bank+v.offset+off,amount);
        n-=amount;off=0;
    }
    return 0;
}
