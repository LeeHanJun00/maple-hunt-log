# 메이플 사냥 일지

사냥 시작과 끝의 조각, 메소, 경험치를 적으면 얼마나 벌었는지 보여 주는 Windows 프로그램입니다.
사냥 타이머, 소재비 횟수, 그래프, 이미지 공유, 친구 랭킹이 있습니다.

| 폴더 | 내용 |
|---|---|
| `program/` | Windows 프로그램. `main.go` 저장과 창, `update.go` 업데이트, `app.html` 화면 |
| `patch/` | 프로그램이 받아 가는 최신 화면과 버전 정보 |
| `m/` | 핸드폰용 랭킹 화면(GitHub Pages). 아직 켜지 않아서 `app.html` 의 `#rphone` 버튼을 숨겨 뒀습니다. `mobile.py` 가 `app.html` 에서 뽑아 만듭니다 |
| `ranking/` | 랭킹용 구글 시트 Apps Script 코드 |
| `web/` | 브라우저로 여는 HTML 한 파일 버전 (자동 업데이트 없음) |

## 새 기능 내보내기

1. `program/app.html` 을 고칩니다.
2. `python3 release.py "바뀐 점"` 을 실행하고 `main` 에 푸시합니다.
3. 몇 분 뒤 쓰고 있는 프로그램에 업데이트 버튼이 뜹니다.

`main.go` 나 `update.go` 를 고쳤을 때는 실행 파일을 새로 나눠 줘야 합니다.
패치를 받으려면 이 저장소가 공개(Public)여야 합니다.

## 실행 파일 만들기

`program/invite.txt` 에 랭킹 초대 주소를 한 줄로 넣습니다(없으면 빈 파일). 이 파일은 저장소에 올리지 않습니다.

```
cd program
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui -X main.base=https://raw.githubusercontent.com/LeeHanJun00/maple-hunt-log/main/patch" -o MapleHuntLog.exe .
```

기록은 각자 PC의 `%APPDATA%\MapleHuntLog` 에만 저장됩니다.
게임 이미지의 권리는 넥슨에 있으며, 이 프로그램은 넥슨과 관계없는 개인 제작물입니다.
레벨업 예상에 쓰는 필요 경험치는 [메애기 경험치표](https://meaegi.com/calc/exp-table)(2026-12-17 기준)에서 옮겼습니다.
