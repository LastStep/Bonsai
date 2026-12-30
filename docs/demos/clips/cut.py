"""Cut the README's GIFs from the raw takes of clips 12 to 15.

  python3 cut.py <clips folder> <out folder> [name ...]

A clip: its take, width, height, the left edge of each Claude Code pane, the boxes (left, top, right, bottom) of a pet's
line, and its steps: (from, to, speed) in the take's seconds, or ('hold', seconds) on the last frame.
"""
import subprocess, os, sys, numpy as np
RAW,DEST=sys.argv[1:3]; FPS=25; OUT=12.5
C={
 'refused':('12-refused',1280,760,[0],[(920,520,1262,554)],[(12.0,14.6,2),(14.6,19.1,2.25),(19.1,21.2,1),('hold',2.6)]),
 'not-done':('13-not-done',1280,760,[0],[(920,520,1262,554)],[(20.0,20.4,1),('hold',0.8),(20.4,22.6,1.3),(22.6,24.4,1),('hold',2.0),(24.4,34.3,7),(37.1,37.7,1),('hold',2.2)]),
 'two-tasks':('14-two-tasks',1640,820,[0,824],[(550,617,806,642),(1346,617,1625,642)],[(13.6,16.9,1),(16.9,18.0,1),('hold',2.8)]),
 'stop':('15-stop',1280,860,[0],[(920,388,1262,422)],[(24.2,30.2,1),('hold',2.0)]),
}
covered=0
for name in sys.argv[3:] or C:
    src,W,H,panes,pet,steps=C[name]
    T0=steps[0][0]; T1=max(x[1] for x in steps if x[0]!='hold')+.2
    raw=subprocess.run(['ffmpeg','-v','error','-ss',str(T0),'-t',str(T1-T0),'-i',os.path.join(RAW,src+'.mp4'),'-r',str(FPS),'-f','rawvideo','-pix_fmt','rgb24','-'],stdout=subprocess.PIPE,check=True).stdout
    v=np.frombuffer(raw,np.uint8).reshape(-1,H,W,3)
    idx=[]
    for s in steps:
        if s[0]=='hold': idx+=[idx[-1]]*int(s[1]*OUT); continue
        t=s[0]
        while t<s[1]: idx.append(int((t-T0)*FPS)); t+=s[2]/OUT
    out=os.path.join(DEST,name+'.gif')
    u,c=np.unique(v[0].reshape(-1,3),axis=0,return_counts=True); bg=u[c.argmax()]; done={}; covered=0
    def clean(i):
        global covered
        f=v[i].copy()
        for x in panes:
            # the header is found by its logo: a wide run of the logo's colour near the top
            z=f[:170,x+50:x+190].astype(int)
            coral=(z[...,0]>220)&(abs(z[...,1]-105)<40)&(abs(z[...,2]-92)<40)
            run=np.array([np.convolve(r,np.ones(9),'valid').max()>=9 for r in coral])
            # in this take the header half scrolls away and only the logo's narrow feet are left
            if name=='not-done': run[:62]|=np.array([np.convolve(q,np.ones(4),'valid').max()>=4 for q in coral[:62]])
            if run.any():
                covered+=1; f[:np.nonzero(run)[0].max()+36,x+8:x+(W//len(panes))-12]=bg
        for a,b,c,d in pet: f[b:d,a:c]=bg
        return f.tobytes()
    p=subprocess.Popen(['ffmpeg','-v','error','-y','-f','rawvideo','-pix_fmt','rgb24','-s',f'{W}x{H}','-r',str(OUT),'-i','-','-vf',
      'split[a][b];[a]palettegen=max_colors=64:stats_mode=full[p];[b][p]paletteuse=dither=none:diff_mode=rectangle','-loop','0',out],stdin=subprocess.PIPE)
    for i in idx:
        if i not in done: done[i]=clean(i)
        p.stdin.write(done[i])
    p.stdin.close(); assert p.wait()==0
    print(name,round(len(idx)/OUT,1),'s',os.path.getsize(out)//1024,'KB, header covered in',covered,'frames')
