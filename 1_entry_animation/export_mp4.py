#!/usr/bin/env python3
"""Offline Canvas frame collector; binds only to loopback."""
import argparse,json,shutil,struct,subprocess,tempfile
from pathlib import Path
from http.server import HTTPServer,BaseHTTPRequestHandler

ap=argparse.ArgumentParser()
ap.add_argument('--port',type=int,default=8080)
ap.add_argument('--output-dir',type=Path,default=Path('/sdcard/Download/Ink_Intro'))
args=ap.parse_args()
if not shutil.which('ffmpeg'):raise SystemExit('Install FFmpeg: pkg install ffmpeg')
args.output_dir.mkdir(parents=True,exist_ok=True)
html=Path(__file__).with_name('export.html').read_bytes()
state={'tmp':None,'last':None}
def abort():
    if state['tmp'] is not None:state['tmp'].cleanup()
    state['tmp']=None
class Handler(BaseHTTPRequestHandler):
    def log_message(self,*a):pass
    def reply(self,code,data,ctype='application/json'):
        self.send_response(code);self.send_header('Content-Type',ctype);self.send_header('Content-Length',str(len(data)));self.send_header('Cache-Control','no-store');self.end_headers();self.wfile.write(data)
    def ok(self,**v):self.reply(200,json.dumps(v,ensure_ascii=False).encode())
    def do_GET(self):
        if self.path=='/':self.reply(200,html,'text/html; charset=utf-8')
        elif self.path=='/video' and state['last']:
            p=state['last'];self.send_response(200);self.send_header('Content-Type','video/mp4');self.send_header('Content-Length',str(p.stat().st_size));self.send_header('Content-Disposition',f'attachment; filename="{p.name}"');self.end_headers()
            with p.open('rb') as f:shutil.copyfileobj(f,self.wfile)
        else:self.reply(404,b'Not found','text/plain')
    def do_POST(self):
        try:
            if self.headers.get('Origin') not in (None,f'http://127.0.0.1:{args.port}',f'http://localhost:{args.port}'):raise ValueError('Origin rejected')
            length=int(self.headers.get('Content-Length','0'))
            if not 0<=length<=20_000_000:raise ValueError('Invalid request size')
            data=self.rfile.read(length)
            if self.path=='/start':
                cfg=json.loads(data);w,h,fps,n=(cfg[k] for k in ('w','h','fps','n'))
                durations=cfg['durations'];direction=cfg['direction']
                if not isinstance(durations,list) or len(durations)!=4 or any(type(d) is not int or not 0<=d<=10000 for d in durations):raise ValueError('Invalid phase durations')
                total=sum(durations)
                if not 0<total<=40000 or direction not in ('forward','reverse') or any(type(x) is not int for x in (w,h,fps,n)) or (w,h) not in [(1920,1080),(1080,1920),(1280,720)] or fps not in (30,60) or n!=(total*fps+999)//1000+1:raise ValueError('Invalid export configuration')
                abort();state.update(tmp=tempfile.TemporaryDirectory(prefix='ink_frames_'),w=w,h=h,fps=fps,n=n,i=0,direction=direction);self.ok()
            elif self.path=='/frame':
                if state['tmp'] is None or state['i']>=state['n']:raise ValueError('No active export')
                if len(data)<24 or data[:8]!=b'\x89PNG\r\n\x1a\n' or data[12:16]!=b'IHDR' or struct.unpack('>II',data[16:24])!=(state['w'],state['h']):raise ValueError('Invalid PNG frame')
                (Path(state['tmp'].name)/f'{state["i"]:04}.png').write_bytes(data);state['i']+=1;self.ok()
            elif self.path=='/finish':
                if state['tmp'] is None or state['i']!=state['n']:raise ValueError('Incomplete frame sequence')
                stem='Ink_Intro_Reversed' if state['direction']=='reverse' else 'Ink_Intro'
                out=args.output_dir/f'{stem}.mp4';i=2
                while out.exists():out=args.output_dir/f'{stem}_{i}.mp4';i+=1
                tmp=out.with_suffix('.partial.mp4')
                try:
                    subprocess.run(['ffmpeg','-hide_banner','-loglevel','error','-y','-framerate',str(state['fps']),'-i',str(Path(state['tmp'].name)/'%04d.png'),'-frames:v',str(state['n']),'-c:v','libx264','-preset','fast','-crf','17','-pix_fmt','yuv420p','-movflags','+faststart',str(tmp)],check=True)
                    tmp.replace(out)
                finally:tmp.unlink(missing_ok=True);abort()
                state['last']=out;print(f'\033[32m[OK] {out}\033[0m',flush=True);self.ok(path=str(out),filename=out.name)
            elif self.path=='/abort':abort();self.ok()
            else:self.reply(404,b'Not found','text/plain')
        except Exception as e:self.reply(400,str(e).encode(),'text/plain; charset=utf-8')
print(f'\033[32m[OK] http://127.0.0.1:{args.port}\033[0m',flush=True)
print('Open the URL in your browser. Ctrl+C to stop.',flush=True)
try:HTTPServer(('127.0.0.1',args.port),Handler).serve_forever()
except KeyboardInterrupt:pass
finally:abort()
