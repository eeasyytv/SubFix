import struct, io, sys
from PIL import Image
src=Image.open('source_icon.jpg').convert('RGB')
px=src.load(); W,H=src.size
# estimate icon colour from darkest pixels
dark=sorted(((sum(px[x,y]),px[x,y]) for x in range(0,W,2) for y in range(0,H,2)))[:400]
col=tuple(sum(c[1][i] for c in dark)//len(dark) for i in range(3))
print('colour',col,file=sys.stderr)
# alpha from distance to white along the colour axis (unmix), using the channel with the most contrast
ch=min(range(3),key=lambda i:col[i])
rgba=Image.new('RGBA',(W,H))
rp=rgba.load()
for y in range(H):
    for x in range(W):
        a=(255-px[x,y][ch])/(255-col[ch])
        a=max(0,min(1,a))
        if a<0.04:a=0
        if a>0.96:a=1
        rp[x,y]=col+(round(a*255),)
bb=rgba.getchannel('A').point(lambda v:255 if v>20 else 0).getbbox()
print('bbox',bb,file=sys.stderr)
c=rgba.crop(bb)
side=max(c.size); pad=round(side*0.06); S=side+2*pad
sq=Image.new('RGBA',(S,S),(0,0,0,0)); sq.paste(c,((S-c.width)//2,(S-c.height)//2))
sizes=[16,24,32,48,64,128,256]
imgs={s:sq.resize((s,s),Image.LANCZOS) for s in sizes}
for s in sizes: imgs[s].save(f'i{s}.png')
sq.resize((512,512),Image.LANCZOS).save('big.png')
# ico file + rsrc data
def dib(im):
    s=im.size[0]; im=im.convert('RGBA')
    hdr=struct.pack('<IiiHHIIiiII',40,s,s*2,1,32,0,0,0,0,0,0)
    p=im.load(); body=bytearray()
    for y in range(s-1,-1,-1):
        for x in range(s):
            r,g,b,a=p[x,y]; body+=bytes((b,g,r,a))
    stride=((s+31)//32)*4
    mask=bytearray()
    for y in range(s-1,-1,-1):
        row=bytearray(stride)
        for x in range(s):
            if p[x,y][3]<128: row[x//8]|=0x80>>(x%8)
        mask+=row
    return hdr+bytes(body)+bytes(mask)
data={}
for s in sizes:
    if s==256:
        b=io.BytesIO(); imgs[s].save(b,'PNG'); data[s]=b.getvalue()
    else: data[s]=dib(imgs[s])
# .ico
ico=struct.pack('<HHH',0,1,len(sizes)); off=6+16*len(sizes); blob=b''
for s in sizes:
    d=data[s]; ico+=struct.pack('<BBBBHHII',s%256,s%256,0,0,1,32,len(d),off+len(blob)); blob+=d
open('icon.ico','wb').write(ico+blob)
# group icon resource
grp=struct.pack('<HHH',0,1,len(sizes))
for i,s in enumerate(sizes): grp+=struct.pack('<BBBBHHIH',s%256,s%256,0,0,1,32,len(data[s]),i+1)
manifest=open('subfix.manifest','rb').read()
LANG=0x409
res={3:{i+1:data[s] for i,s in enumerate(sizes)},14:{1:grp},24:{1:manifest}}
# layout
types=sorted(res)
off=16+8*len(types)
tdir={};ndir={};ldir={}
for t in types:
    tdir[t]=off; off+=16+8*len(res[t])
    for n in sorted(res[t]):
        ldir[(t,n)]=off; off+=24
dent={}
for t in types:
    for n in sorted(res[t]): dent[(t,n)]=off; off+=16
rawoff={}
for t in types:
    for n in sorted(res[t]):
        off=(off+3)&~3; rawoff[(t,n)]=off; off+=len(res[t][n])
total=(off+3)&~3
sec=bytearray(total)
def dirhdr(o,n): struct.pack_into('<IIHHHH',sec,o,0,0,0,0,0,n)
dirhdr(0,len(types))
for i,t in enumerate(types): struct.pack_into('<II',sec,16+8*i,t,0x80000000|tdir[t])
relocs=[]
for t in types:
    ns=sorted(res[t]); dirhdr(tdir[t],len(ns))
    for i,n in enumerate(ns):
        struct.pack_into('<II',sec,tdir[t]+16+8*i,n,0x80000000|ldir[(t,n)])
        dirhdr(ldir[(t,n)],1); struct.pack_into('<II',sec,ldir[(t,n)]+16,LANG,dent[(t,n)])
        d=res[t][n]
        struct.pack_into('<IIII',sec,dent[(t,n)],rawoff[(t,n)],len(d),0,0)
        sec[rawoff[(t,n)]:rawoff[(t,n)]+len(d)]=d
        relocs.append(dent[(t,n)])
# COFF
nrel=len(relocs); secoff=20+40; reloff=secoff+total; symoff=reloff+10*nrel
f=struct.pack('<HHIIIHH',0x8664,1,0,symoff,2,0,0)
f+=struct.pack('<8sIIIIIIHHI',b'.rsrc',0,0,total,secoff,reloff,0,nrel,0,0x40000040)
f+=bytes(sec)
for r in relocs: f+=struct.pack('<IIH',r,0,3)  # ADDR32NB vs symbol 0
f+=struct.pack('<8sIhHBB',b'.rsrc',0,1,0,3,1)+struct.pack('<IHHBBBB',total,nrel,0,0,0,0,0)[:0]
# aux record (18 bytes): length, nreloc, nlinenum, checksum, number, selection
f+=struct.pack('<IHHIHBBB',total,nrel,0,0,0,0,0,0)+b'\0'
f+=struct.pack('<I',4)
open('/tmp/ic/rsrc_windows_amd64.syso','wb').write(f)
print('syso',len(f),file=sys.stderr)
