#!/usr/bin/env python3
"""핸드폰용 랭킹 화면 m/index.html 을 program/app.html 에서 뽑아 만든다. release.py 가 함께 부른다."""
import json, pathlib, re, shutil

root = pathlib.Path(__file__).parent


def build():
    app = (root / 'program/app.html').read_text('utf-8')
    lines = app.split('\n')

    def pick(start, end=None):
        i = [n for n, l in enumerate(lines) if l.startswith(start)]
        assert len(i) == 1, start
        j = i[0]
        while end and not lines[j].startswith(end):
            j += 1
        return '\n'.join(lines[i[0]:j + 1])

    style = re.search(r'<style>\n(.*?)</style>', app, re.S).group(1)
    js = '\n'.join([pick('const ic='), pick('const $=i=>document.getElementById(i),esc='), pick('const pad='), pick('const POT='), pick('const won='), pick('const cnt='),
                    pick('const plus='), pick('const RM='), pick('const starts='), pick('const since='),
                    pick('const NET='), pick('const ask=', ' if(!o.ok'), pick('const rsay='),
                    pick('const rshow=', "$('rp').onclick=")])
    (root / 'm').mkdir(exist_ok=True)
    (root / 'm/index.html').write_text(PAGE.replace('/*STYLE*/', style).replace('/*RANK*/', js), 'utf-8')
    shutil.copy(root / 'program/icon.png', root / 'm/icon.png')
    (root / 'm/app.webmanifest').write_text(json.dumps({
        'name': '메이플 랭킹', 'short_name': '메이플 랭킹', 'id': './', 'start_url': './', 'scope': './', 'display': 'standalone',
        'background_color': '#0a0d3a', 'theme_color': '#0a0d3a',
        'icons': [{'src': 'icon.png', 'sizes': '256x256', 'type': 'image/png'},
                  {'src': 'icon-512.png', 'sizes': '512x512', 'type': 'image/png'}]}, ensure_ascii=False, indent=1) + '\n', 'utf-8')


PAGE = '''<!DOCTYPE html>
<html lang="ko"><head><meta charset="utf-8">
<!-- mobile.py 가 만든 파일입니다. 직접 고치지 마세요. -->
<title>메이플 랭킹</title>
<meta name="viewport" content="width=device-width,initial-scale=1,viewport-fit=cover">
<meta name="color-scheme" content="dark"><meta name="theme-color" content="#0a0d3a">
<meta name="robots" content="noindex"><meta name="referrer" content="no-referrer">
<meta name="apple-mobile-web-app-capable" content="yes"><meta name="mobile-web-app-capable" content="yes">
<link rel="icon" href="icon.png"><link rel="apple-touch-icon" href="icon.png">
<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Black+Han+Sans&family=Noto+Sans+KR:wght@400;500;700&display=swap" media="print" onload="this.media='all'">
<style>
/*STYLE*/
main{padding-top:max(24px,env(safe-area-inset-top))}#tip{margin-top:24px;color:var(--soft);font-size:14px}
</style></head><body><main><header><h1>메이플 사냥 일지</h1></header>
<div id="join" hidden><h2 style="margin-bottom:8px">PC와 연결해 주세요</h2><p>PC 프로그램의 [랭킹]에서 [핸드폰으로 보기]를 누르고, 나온 QR 코드를 핸드폰 카메라로 찍으면 순위가 열려요.</p></div>
<div id="room" hidden><div class="top" style="margin-bottom:12px"><h2>우리 방 랭킹</h2><small id="rn"></small></div><div class="tabs" id="rp"></div><div class="tabs" id="rm"></div><p id="gap"></p><ol id="rl"></ol>
<div class="row" style="margin-top:20px"><button type="button" id="rre" style="width:100%">새로고침</button></div>
<div class="row" style="margin-top:8px"><button type="button" class="go" id="inst" style="width:100%" hidden>앱 설치</button></div>
<div id="tip"><p id="how">브라우저 메뉴에서 [홈 화면에 추가]를 누르면 다음부터 QR 코드 없이 바로 열려요.</p><p>켜 두면 30초마다 저절로 새로 바뀌어요. 이 화면의 주소에는 내 참가 정보가 들어 있으니 다른 사람에게 보내지 마세요.</p></div></div>
<p id="rmsg" role="status"></p></main>
<script>
// 주소의 # 뒤(서버로 보내지지 않는 부분)에 담긴 참가 정보로 순위를 읽기만 한다.
// 홈 화면에 추가해도 이어지도록 # 는 지우지 않고, 이 기기에도 기억해 둔다.
let room=null,crowd=null,rp='d',rm=0,busy=false;
const WHY={gone:'이 방에서 나간 상태예요. PC에서 다시 참가한 뒤 새 QR 코드를 찍어 주세요.'};
/*RANK*/
const GAS=/^https:\\/\\/script\\.google\\.com\\/(a\\/[\\w.-]+\\/)?macros\\/(s|[\\w.-]+\\/s)\\/[\\w-]+\\/exec$/;
const link=()=>{const q=new URLSearchParams(location.hash.slice(1)),r={key:q.get('k')||'',url:q.get('u')||''};if(/^[\\w-]+$/.test(r.url))r.url='https://script.google.com/macros/s/'+r.url+'/exec';if(/^[0-9a-f]{32}$/.test(r.key)&&GAS.test(r.url))return r;return null};
const load=async()=>{if(!room||busy)return;const me=room;busy=true;$('rre').disabled=true;try{const o=await ask(me,{action:'list',from:since()});if(room===me){crowd=o.members;rsay('')}}catch(e){if(room===me){rsay(e.code==='gone'?WHY.gone:e.code?e.message:'순위를 불러오지 못했어요. 인터넷 연결을 확인하고 새로고침을 눌러 주세요.',1);if(e.code==='gone')crowd=[]}}busy=false;$('rre').disabled=false;rshow();if(crowd&&!crowd.length)$('gap').textContent='';if(room!==me)load()};
const begin=()=>{room=link();try{if(room)localStorage.setItem('maple-hunt-phone',JSON.stringify(room));else room=JSON.parse(localStorage.getItem('maple-hunt-phone')||'null')}catch(e){}crowd=null;rshow();load()};
$('rre').onclick=load;addEventListener('hashchange',begin);document.addEventListener('visibilitychange',()=>{if(!document.hidden)load()});setInterval(()=>{if(!document.hidden)load()},30000);begin();
// 안드로이드: 앱 설치 버튼. 설치한 앱은 크롬과 저장소를 함께 써서 참가 정보가 이어진다.
// 아이폰은 저장소가 나뉘므로 manifest 를 넣지 않는다. 그래야 # 가 든 지금 주소가 그대로 아이콘이 된다.
if(/Android/i.test(navigator.userAgent)){const l=document.createElement('link');l.rel='manifest';l.href='app.webmanifest';document.head.append(l);let ev=null;addEventListener('beforeinstallprompt',e=>{e.preventDefault();ev=e;$('inst').hidden=false});$('inst').onclick=async()=>{$('inst').hidden=true;if(ev)await ev.prompt();ev=null};addEventListener('appinstalled',()=>$('inst').hidden=true)}
if(matchMedia('(display-mode: standalone)').matches||navigator.standalone)$('how').hidden=true;
else if(/iPhone|iPad/.test(navigator.userAgent))$('how').textContent='앱처럼 쓰려면 사파리 아래쪽 공유 버튼을 누르고 [홈 화면에 추가]를 고르세요. 다음부터는 QR 코드 없이 바로 열려요.';
</script></body></html>
'''

if __name__ == '__main__':
    build()
