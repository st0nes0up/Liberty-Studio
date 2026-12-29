"""Offline ARM integration test. Pass the original 04.88 path after running build.sh.
Radio queue, lock, diagnostics, VGS printf and voice queue are test boundaries.
"""
from package import overlay, image, sym, struct
from unicorn import Uc, UC_ARCH_ARM, UC_MODE_THUMB, UC_MODE_MCLASS, UC_HOOK_CODE
from unicorn.arm_const import *
base=0xc010000
ram=0x20000000
pair,frame,zero,dest=ram+0x1000,ram+0x2000,ram+0x3000,ram+0x4000
end=0x1001000
cpu=Uc(UC_ARCH_ARM,UC_MODE_THUMB|UC_MODE_MCLASS)
for a in (base,0x2c010000):
    cpu.mem_map(a,0x230000)
    cpu.mem_write(a,bytes(overlay))
cpu.mem_map(0x35000,4096)
cpu.mem_map(0x200000,0x100000)
cpu.mem_map(ram,0x100000)
cpu.mem_map(0x1000000,0x2000)
regs=[UC_ARM_REG_R0,UC_ARM_REG_R1,UC_ARM_REG_R2,UC_ARM_REG_R3]
def word(a): return int.from_bytes(cpu.mem_read(a,4),'little')
def r(i):return cpu.reg_read(regs[i])

def diagnostic(c,a,size,u):
    c.reg_write(UC_ARM_REG_PC,c.reg_read(UC_ARM_REG_LR))
for offset in (0x9b4b0,0x11f228,0x11997c):
    cpu.hook_add(UC_HOOK_CODE,diagnostic,begin=base+offset,end=base+offset)
for table in (0x1378,0x13d4,0x13e0):
    start,to,stop=struct.unpack_from('<III',image,table)
    code=image[start-0x2c010000:stop-0x2c010000]
    cpu.mem_write(to-ram+0x200000,code)
    cpu.mem_write(to,code)
cpu.mem_write(0x20019820,bytes(overlay[0x1a2284:0x1c0058]))
def run(entry,*args):
    for reg,val in zip(regs,args):cpu.reg_write(reg,val)
    cpu.reg_write(UC_ARM_REG_SP,ram+0x70000)
    cpu.reg_write(UC_ARM_REG_LR,end+1)
    cpu.emu_start((sym[entry] if isinstance(entry,str) else base+entry)|1,end,count=2000000)
    assert cpu.reg_read(UC_ARM_REG_PC)==end
    return r(0)
cfg=word(base+0x114ef0)+0x90
assert cfg==0x20097240
cpu.mem_write(cfg,bytes.fromhex('11661166113211331144114401f201f3'))

cpu.mem_write(word(base+0x70fc0)+0x26,b'\x01\x00')
dev=word(base+0x9ad64)
assert dev==0x200564bc
cases={}
from itertools import product
for fields in product(range(4),range(2),range(2),range(3)):
    cpu.mem_write(dev+0xa8,bytes(fields))
    cases.setdefault(run(0x98344),bytes(fields))
print('Stock HFP states from 48 RAM combinations',sorted(cases))
def until(a,b):
    cpu.reg_write(UC_ARM_REG_SP,ram+0x70000)
    cpu.emu_start(base+a+1,base+b,count=2000000)
    assert cpu.reg_read(UC_ARM_REG_PC)==base+b
# Re-run actual .data startup, then the startup callback after BSS clear.
cpu.mem_write(0x200a2228,b'\xa5'*48)
cpu.mem_write(0x20019910,bytes(4))
until(0x32,0x46)
assert word(0x20019910)==0x200a2258
until(0x4d092,0x4d09a)
assert word(sym['current'])==sym['initial']
assert word(sym['scratch_pcm'])==sym['silence']
assert run(0x658ec,32)==0x200a2258
assert word(0x20019910)==0x200a2278
print('Startup callback initialized state and next stock allocation excluded the 48-byte reservation')
cpu.mem_write(dev+0xa8,cases[9])
queue=[]; forwarded=[]
def boundary(c,a,s,u):
    if a==base+0xe6470:
        queue.append(bytes(c.mem_read(r(1),6)))
    elif a==base+0x78100:
        assert r(0)==0x801f and r(2)==6
        forwarded.append(bytes(c.mem_read(r(1),6)))
    c.reg_write(UC_ARM_REG_R0,0)
    c.reg_write(UC_ARM_REG_PC,c.reg_read(UC_ARM_REG_LR))
for a in (base+0xe6470,base+0x78100):cpu.hook_add(UC_HOOK_CODE,boundary,begin=a,end=a)
link=ram+0xcf000
cpu.mem_write(word(base+0x70f3c)+0x44,struct.pack("<I",link))
cpu.mem_write(link+0x4c,bytes(1))
cpu.mem_write(word(base+0x70fc0)+0x26,bytes(2))
ch=ram+0xd1000
other=ch+0x200
sent=[]
def capture(c,a,s,u):
    if a==base+0xc93f8:
        sent.append((r(0),bytes(c.mem_read(r(2),r(3)))))
    c.reg_write(UC_ARM_REG_R0,0)
    c.reg_write(UC_ARM_REG_PC,c.reg_read(UC_ARM_REG_LR))
for off in (0xc0010,0xc0038,0xc93f8):
    cpu.hook_add(UC_HOOK_CODE,capture,begin=base+off,end=base+off)
def setlink(i,addr,state):
    cpu.mem_write(dev+0xfc*i+0xa4,struct.pack('<I',addr))
    if addr:cpu.mem_write(addr+0xec,bytes([state]))
def tap(side):
    msg=ram+0xc2000
    cpu.mem_write(msg,struct.pack('<II',side,9))
    run(0x110d9c,msg)
for x,y,target in [(6,0,ch),(0,7,other),(5,0,None),(6,7,None),(0,0,None)]:
    setlink(0,ch if x else 0,x)
    setlink(1,other if y else 0,y)
    sent.clear()
    tap(4);tap(8)
    print(x,y,sent)
    assert sent==([(target,b'AT+VGM=0\r'),(target,b'AT+VGM=8\r')] if target else [])
setlink(0,ch,6)
cpu.mem_write(cfg+5,bytes([0x52]))
sent.clear()
tap(4);tap(8)
assert len(sent)==2
sent.clear()
for state in (1,0):
    idx=word(sym['initial']+20)+1
    cpu.mem_write(sym['initial'],struct.pack('<6I',state,1 if state else 2,255,1,1,idx))
    msg=ram+0xc2000
    cpu.mem_write(msg,struct.pack('<5BI',0x87,76,52,65,state,idx))
    run('peer_ack',0,msg,9)
    run('peer_ack',0,msg,9)
assert sent==[(ch,b'AT+VGM=0\r'),(ch,b'AT+VGM=8\r')],sent
print('Silent mode, peer confirmation and duplicate suppression passed')
def inbound(g):
    cpu.reg_write(UC_ARM_REG_R4,ch)
    cpu.reg_write(UC_ARM_REG_R3,g)
    until(0xca8a4,0xca8a8)
    assert cpu.mem_read(ch+0xee,1)==bytes([g])
    assert r(3)==g
for level in range(1,16):
    inbound(level)
    sent.clear()
    tap(4)
    inbound(0)
    tap(8)
    assert sent==[(ch,b'AT+VGM=0\r'),(ch,f'AT+VGM={level}\r'.encode())],sent
inbound(0)
sent.clear()
tap(4);tap(8)
assert sent==[(ch,b'AT+VGM=0\r')],sent
# Stock printf reads unmodeled ROM. Substitute its VGS decimal conversion only.
def fmt(c,a,size,u):
    assert bytes(c.mem_read(r(1),11))==b'AT+VGS=%d\r\x00'
    txt=f'AT+VGS={r(2)}\r'.encode()
    c.mem_write(r(0),txt+b'\0')
    c.reg_write(UC_ARM_REG_R0,len(txt))
    c.reg_write(UC_ARM_REG_PC,c.reg_read(UC_ARM_REG_LR))
cpu.hook_add(UC_HOOK_CODE,fmt,begin=base+0x11f138,end=base+0x11f138)
def connect():
    sent.clear()
    cpu.reg_write(UC_ARM_REG_R0,ch)
    cpu.reg_write(UC_ARM_REG_R1,7)
    until(0x98f40,0x98f44)
    assert r(0)==1
connect()
assert sent==[(ch,b'AT+VGS=7\r')],sent
inbound(5);tap(4)
connect()
assert sent==[(ch,b'AT+VGS=7\r'),(ch,b'AT+VGM=0\r')],sent
inbound(11);tap(8)
assert sent[-1]==(ch,b'AT+VGM=11\r')
print('15 gain levels, mute echo, independent host zero, muted and live reconnect passed')

# Stop at the original play/pause handler. Check both gesture slots.
play_events = []
def play(c, addr, size, data):
    play_events.append(addr)
    c.reg_write(UC_ARM_REG_PC, c.reg_read(UC_ARM_REG_LR))
cpu.hook_add(UC_HOOK_CODE, play, begin=base+0x110a64, end=base+0x110a64)
for status in (6, 8, 9, 18):
    cpu.mem_write(dev+0xa8, cases[status])
    for side in (4,8):
        play_events.clear()
        run('ui_event',side,8)
        assert len(play_events)==1, (status, side)
print("Single taps reached the play/pause handler in music and hands-free modes")
