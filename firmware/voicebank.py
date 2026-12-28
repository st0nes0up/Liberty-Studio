"""Generate offline voice assets, never an OTA file."""
from pathlib import Path
import struct,subprocess,zlib
names='muted unmuted on transparent off unknown low 20 40 60 80 100 left right case'.split()
ids=[64,65,4,6,5,66,67,68,69,70,71,72,74,75,76]
def generate(bright=False):
    data=bytearray()
    headers=bytearray(struct.pack('<III',1,0,len(ids)))
    for name,i in zip(names,ids):
        sbc=subprocess.check_output(['ffmpeg','-loglevel','error','-i','sounds/'+name+'.wav',*( ['-af','asetrate=18000,aresample=16000'] if bright else [] ),'-ar','16000','-ac','1','-c:a','sbc','-b:a',('50k' if bright else '64k'),'-f','sbc','-'])
        assert sbc.startswith(b'\x9c') and len(sbc)>300
        headers+=struct.pack('<III',i,16+12*len(ids)+len(data),len(sbc))
        data+=sbc
    bank=headers+struct.pack('<I',zlib.crc32(data))+data
    assert len(bank)<0x25800
    Path('bright.dat' if bright else 'voice.dat').write_bytes(bank)
    print('Voice data',len(bank),'bytes')
if __name__=='__main__':generate();generate(True)
