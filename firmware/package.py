"""Repack the local A3947 build. No Bluetooth or device writes."""
import hashlib, lzma, zlib, struct, sys
from pathlib import Path

if not __debug__: raise RuntimeError("Enable assertions")
tag=b'CRC32_OF_IMAGE=0x'
def checksum(d):return f'{zlib.crc32(d):08X}'.encode('ascii')
def decode(raw):
    assert raw[:4]==b'\xff'*4
    at=4
    out=[]
    for i in range(8):
        length=int.from_bytes(raw[at:at+4],'big')
        data=raw[at+4:at+4+length]
        assert len(data)==length and data[:13]==bytes.fromhex('5d00000004ffffffffffffffff')
        section=lzma.LZMADecompressor(format=lzma.FORMAT_ALONE)
        segment=section.decompress(data,max_length=262145)
        assert not section.unused_data and section.eof
        assert len(segment)==262144 or (i==7 and 0<len(segment)<262144)
        out.append(segment)
        at+=4+length
    assert raw[at:]==tag+checksum(raw[:at]+tag)+b'\n'
    return b''.join(out)
stock=Path(sys.argv[1])
assert hashlib.sha256(stock.read_bytes()).hexdigest()=='b9dccb89e2c17f6d0e26be0e0af0b7d77bb984e059c9f1d1b5e822e084074516'
image=decode(stock.read_bytes())
assert hashlib.sha256(image).hexdigest()=='1257c0eb5d78c6332c7cd34273a770c320514dc4d02ebc69f9f9f3232df95d44'
sym={k:int(a,16) for a,t,k in (l.split() for l in Path('symbols.txt').read_text().splitlines()) if t in ('T','B','b','t','R')}

assert image[0x110dbe:0x110dc2]==bytes.fromhex('fff79fff')
assert len(Path('event.bin').read_bytes())==4
# Retain the stock terminal metadata as one unit after the test code and bank.
tail=0x1c0058
assert image[tail:].startswith(b'\nCHIP=best1502x')
overlay=bytearray(image[:tail])
assert image[0x66c34:0x66c38]==bytes.fromhex('0ef0d6fd')
overlay[0x66c34:0x66c38]=Path('rolecall.bin').read_bytes()
overlay[0x110dbe:0x110dc2]=Path('event.bin').read_bytes()
for offset,original,name in [(0x1a6bcc,0xc1061e1,'msbc'),(0x1a6bdc,0xc106681,'cvsd')]:
    assert struct.unpack_from('<I',image,offset)[0]==original
    struct.pack_into('<I',overlay,offset,sym[name]|1)
assert struct.unpack_from('<I',overlay,0x1a2374)[0]==0x200a2228
assert overlay[0x4d0cc:0x4d0d0]==bytes(4)
struct.pack_into('<I',overlay,0x1a2374,0x200a2258)
struct.pack_into('<I',overlay,0x4d0cc,sym['boot_controls']|1)
assert overlay[0xe6f5c:0xe6f60]==bytes.fromhex('fff752fe')
overlay[0xe6f5c:0xe6f60]=Path('voicecall.bin').read_bytes()
assert image[0xe6dc0:0xe6dc4]==bytes.fromhex('38f062fb')
overlay[0xe6dc0:0xe6dc4]=Path('feed.bin').read_bytes()
for at,expected,section in [(0x98f40,'48f026fa','connect'),(0xca8a4,'84f8ee30','gain')]:
    patch=Path(section+'.bin').read_bytes()
    assert len(patch)==4 and overlay[at:at+4]==bytes.fromhex(expected)
    overlay[at:at+4]=patch
assert len(overlay)<0x1c0800
overlay.extend(bytes([255])*(0x1c0800-len(overlay)))
overlay.extend(Path('controls.bin').read_bytes())
overlay.extend(bytes([255])*(0x1c2000-len(overlay)))
overlay.extend(Path('voice.dat').read_bytes())
overlay.extend(bytes((-len(overlay))%4))
overlay.extend(Path('bright.dat').read_bytes())
overlay.extend(b"Liberty Studio 1.0.0 HFP".ljust(256,b"\xff"))
overlay.extend(bytes([255])*((tail-len(overlay))%256))
for p in (12,0x9cd0):
    assert struct.unpack_from('<I',overlay,p)[0]==0x2c010000+tail
    struct.pack_into('<I',overlay,p,0x2c010000+len(overlay))
overlay.extend(image[tail:])
assert len(overlay)<=0x230000 and len(overlay)%256==len(image)%256
for off,old,name in [(0x18f9d8,0xc08f509,'peer_received'),(0x18f9e0,0xc08f44d,'peer_timeout'),(0x18f9e4,0xc08f34d,'peer_ack')]:
    assert struct.unpack_from('<I',overlay,off)[0]==old
    struct.pack_into('<I',overlay,off,sym[name]|1)
def build(stock):
    raw=Path(stock).read_bytes()
    assert hashlib.sha256(raw).hexdigest()=='b9dccb89e2c17f6d0e26be0e0af0b7d77bb984e059c9f1d1b5e822e084074516'
    assert decode(raw)==image
    app=bytes(overlay)
    start=app.rindex(tag)+len(tag)
    assert app[start:start+9]==b'00000000\n' and app[7*262144:].count(tag)==1
    app=app[:start]+checksum(app[:start])+app[start+8:]
    assert int(app[start:start+8],16)==zlib.crc32(app[:start])!=0
    assert len(app)<0x230000 and app[-16:]==image[-16:]
    assert struct.unpack_from('<I',app,12)[0]==0x2c010000+len(app)-(len(image)-tail)
    data=b'\xff'*4
    for i in range(0,len(app),262144):
        chunk=lzma.compress(app[i:i+262144],format=lzma.FORMAT_ALONE,filters=[dict(id=lzma.FILTER_LZMA1,dict_size=1<<26)])
        data+=struct.pack('>I',len(chunk))+chunk
    data+=tag
    data+=checksum(data)+b'\n'
    assert len(data)<=((len(data)-4+255)&~255)<0x1be000 and decode(data)==app
    return data,app
if __name__=='__main__':
    data,app=build(sys.argv[1])
    print(hashlib.sha256(data).hexdigest())
    Path('Liberty-Studio-1.0.0.ota').write_bytes(data)
