#!/usr/bin/env python3
"""새 패치 만들기: python3 release.py "바뀐 점"

program/app.html 의 버전을 올리고 patch/ 에 내보낸다. main 에 푸시하면
쓰고 있는 프로그램에 업데이트 버튼이 뜬다. 실행 파일(Go)도 함께 바꿔야만
도는 화면이면 update.go 의 core 를 올리고 --core 로 그 숫자를 준다.
"""
import argparse, hashlib, json, pathlib, re

import mobile

root = pathlib.Path(__file__).parent
a = argparse.ArgumentParser()
a.add_argument('note')
a.add_argument('--core', type=int)
a = a.parse_args()

manifest = root / 'patch/version.json'
old = json.loads(manifest.read_text('utf-8')) if manifest.exists() else {'version': 0, 'core': 2}
version = old['version'] + 1

app = root / 'program/app.html'
html, n = re.subn(r'(<meta name="app-version" content=")\d+', rf'\g<1>{version}', app.read_text('utf-8'))
assert n == 1, 'app-version 을 찾지 못했어요'
assert 'script.google.com/macros/s/AK' not in html, '초대 주소가 들어 있어요. 빼고 다시 해 주세요'
data = html.encode()
app.write_bytes(data)

manifest.parent.mkdir(exist_ok=True)
(root / f'patch/app-{version}.html').write_bytes(data)
manifest.write_text(json.dumps({'version': version, 'core': a.core or old['core'],
                                'sha256': hashlib.sha256(data).hexdigest(), 'note': a.note},
                               ensure_ascii=False, indent=1) + '\n', 'utf-8')
for f in root.glob('patch/app-*.html'):  # 바로 전 버전까지만 남긴다
    if int(f.stem[4:]) < version - 1:
        f.unlink()
mobile.build()
print('버전', version)
