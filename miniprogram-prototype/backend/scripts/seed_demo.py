"""Seed a small, clearly marked local demo through the admin API.

Run from backend/: python3 scripts/seed_demo.py
Requires Pillow and the local .env created for docker compose.
"""

import io
import json
import os
import pathlib
import urllib.error
import urllib.parse
import urllib.request
import uuid

from PIL import Image, ImageDraw


ROOT = pathlib.Path(__file__).resolve().parents[1]
BASE = os.environ.get("DEMO_API_BASE", "http://localhost:18090/v1")
TITLE = "【演示】小种子的旅程"
AUDIO_DIR = ROOT / "scripts" / "demo_audio"
PAGES = [
    ("小种子睡在松软的泥土里。", "A little seed slept in the soft soil.", "小", "xiǎo", "small"),
    ("春雨轻轻落下，小种子喝饱了水。", "Spring rain fell softly, and the seed drank its fill.", "雨", "yǔ", "rain"),
    ("太阳暖暖地照着，小种子长出了新芽。", "The warm sun shone, and the seed grew a new sprout.", "芽", "yá", "sprout"),
]
CHAR_AUDIO = {"小": "char-xiao", "雨": "char-yu", "芽": "char-ya"}


def read_env():
    result = {}
    for line in (ROOT / ".env").read_text().splitlines():
        if line and not line.startswith("#") and "=" in line:
            key, value = line.split("=", 1)
            result[key] = value.strip().strip("'\"")
    return result


def call(method, path, data=None, token=None, match=None, content_type="application/json"):
    body = json.dumps(data, ensure_ascii=False).encode() if content_type == "application/json" and data is not None else data
    headers = {"Content-Type": content_type}
    if token:
        headers["Authorization"] = "Bearer " + token
    if match is not None:
        headers["If-Match"] = str(match)
    request = urllib.request.Request(BASE + path, data=body, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=20) as response:
            return json.load(response).get("data")
    except urllib.error.HTTPError as error:
        raise RuntimeError(f"{method} {path}: HTTP {error.code} {error.read().decode()}") from error


def artwork(index):
    palettes = [
        ((242, 183, 91), (253, 232, 183), (118, 174, 83)),
        ((114, 188, 221), (221, 242, 244), (89, 164, 112)),
        ((149, 127, 201), (229, 220, 248), (100, 168, 113)),
        ((246, 173, 119), (255, 231, 203), (87, 166, 105)),
    ]
    sky, ground, leaf = palettes[index]
    image = Image.new("RGB", (960, 720), ground)
    draw = ImageDraw.Draw(image)
    draw.rectangle((0, 0, 960, 480), fill=sky)
    draw.ellipse((690, 85, 840, 235), fill=(255, 241, 183))
    draw.ellipse((-80, 420, 520, 800), fill=ground)
    draw.ellipse((390, 400, 1100, 840), fill=leaf)
    draw.line((470, 530, 470, 300), fill=(67, 111, 64), width=18)
    draw.ellipse((355, 330, 485, 410), fill=leaf)
    draw.ellipse((460, 275, 595, 365), fill=leaf)
    draw.ellipse((430, 225, 510, 315), fill=(244, 218, 97))
    output = io.BytesIO()
    image.save(output, format="PNG")
    return output.getvalue()


def upload_bytes(token, name, kind, mime, content):
    boundary = uuid.uuid4().hex
    body = (f"--{boundary}\r\nContent-Disposition: form-data; name=\"type\"\r\n\r\n{kind}\r\n"
            f"--{boundary}\r\nContent-Disposition: form-data; name=\"file\"; filename=\"{name}\"\r\n"
            f"Content-Type: {mime}\r\n\r\n").encode() + content + f"\r\n--{boundary}--\r\n".encode()
    return call("POST", "/admin/assets", body, token, content_type=f"multipart/form-data; boundary={boundary}")


def upload(token, index):
    return upload_bytes(token, f"demo-seed-{index}.png", "image", "image/png", artwork(index))


def upload_audio(token, stem):
    path = AUDIO_DIR / f"{stem}.mp3"
    return upload_bytes(token, path.name, "audio", "audio/mpeg", path.read_bytes())


def main():
    if urllib.parse.urlparse(BASE).hostname not in {"localhost", "127.0.0.1"}:
        raise RuntimeError("演示数据脚本只允许写入本机 API")
    env = read_env()
    login = call("POST", "/admin/auth/login", {"account": env["ADMIN_BOOTSTRAP_ACCOUNT"], "password": env["ADMIN_BOOTSTRAP_PASSWORD"]})
    token = login["accessToken"]

    existing = call("GET", "/admin/stories?q=" + urllib.parse.quote(TITLE), token=token)
    if existing:
        story_id = existing[0]["id"]
        print(f"演示绘本已存在：{story_id}")
    else:
        current_tax = call("GET", "/admin/taxonomies", token=token)
        for kind, code, name, icon, color in [
            ("styles", "demo-watercolor", "水彩", "🎨", "#F4E9DC"),
            ("scenes", "demo-meadow", "草地", "🌱", "#E7F2DE"),
            ("age-groups", "3-4", "3-4岁", "🌼", "#FCEED8"),
        ]:
            key = "ageGroups" if kind == "age-groups" else kind
            if not any(x["code"] == code for x in current_tax[key]):
                call("POST", f"/admin/taxonomies/{kind}", {"code": code, "nameZh": name, "icon": icon, "color": color, "enabled": True, "sortOrder": 10}, token)

        images = [upload(token, i) for i in range(4)]
        story = call("POST", "/admin/stories", {
            "titleZh": TITLE, "titleEn": "The Little Seed's Journey",
            "coverAssetId": images[0]["id"], "summaryImageAssetId": images[3]["id"],
            "styleCode": "demo-watercolor", "sceneCode": "demo-meadow",
            "ageMin": 3, "ageMax": 4, "tags": ["演示数据", "成长"],
            "summaryZh": "小种子在阳光和雨水的陪伴下，慢慢长成了一株小苗。",
            "summaryEn": "With sunshine and rain, the little seed grew into a sprout.",
        }, token)
        story_id, revision = story["id"], story["revision"]
        for index, (zh, en, char, pinyin, meaning) in enumerate(PAGES, 1):
            zh_audio = upload_audio(token, f"page-{index}-zh")
            en_audio = upload_audio(token, f"page-{index}-en")
            page = call("POST", f"/admin/stories/{story_id}/pages", {
                "storyZh": zh, "storyEn": en, "imageAssetId": images[index]["id"],
                "learningChar": char, "learningPinyin": pinyin, "learningMeaning": meaning,
                "audioZhAssetId": zh_audio["id"], "audioEnAssetId": en_audio["id"],
            }, token, match=revision)
            revision = page["revision"]
        call("POST", f"/admin/stories/{story_id}/publish", {}, token, match=revision)
        print(f"已发布演示绘本：{story_id}，3 页")

    story = call("GET", f"/admin/stories/{story_id}", token=token)
    missing_audio = [(page, lang) for page in story["pages"] for lang in ("zh", "en")
                     if not page.get(f"audio{lang.capitalize()}Url")]
    if missing_audio:
        if story["status"] == "published":
            story = call("POST", f"/admin/stories/{story_id}/unpublish", {"reason": "补齐演示朗读音频"}, token)
        revision = story["revision"]
        for page, lang in missing_audio:
            asset = upload_audio(token, f"page-{page['pageNum']}-{lang}")
            updated = call("PATCH", f"/admin/stories/{story_id}/pages/{page['id']}",
                           {f"audio{lang.capitalize()}AssetId": asset["id"]}, token, match=revision)
            revision = updated["revision"]
        call("POST", f"/admin/stories/{story_id}/publish", {}, token, match=revision)
        print("已补齐演示绘本朗读音频")

    existing_chars = call("GET", "/admin/characters?pageSize=100", token=token)
    by_char = {item["char"]: item for item in existing_chars}
    for _, _, char, pinyin, meaning in PAGES:
        current = by_char.get(char)
        if current and current.get("audioUrl"):
            continue
        audio = upload_audio(token, CHAR_AUDIO[char])
        if current:
            call("PATCH", f"/admin/characters/{current['id']}", {"audioUrl": audio["url"]}, token)
        else:
            call("POST", "/admin/characters", {"char": char, "pinyin": pinyin,
                "meaning": meaning, "audioUrl": audio["url"]}, token)
    print("演示汉字与发音已就绪")

    featured = call("GET", "/admin/featured-stories", token=token)
    ids = [str(x["storyId"]) for x in featured]
    if story_id not in ids:
        call("PUT", "/admin/featured-stories", {"storyIds": [story_id] + ids}, token)

    config = call("GET", "/admin/app-config/tab-bar", token=token)
    default_labels = ["首页", "分类", "学习", "我的"]
    if [x["text"] for x in config["items"]] == default_labels:
        items = config["items"]
        items[1]["text"] = "发现"
        config["items"] = [items[0], items[2], items[1], items[3]]
        call("PUT", "/admin/app-config/tab-bar", config, token)
        print("已配置演示菜单： 首页 / 学习 / 发现 / 我的")
    else:
        print("菜单已有自定义设置，未覆盖")

    layout = call("GET", "/admin/app-config/home-layout", token=token)
    defaults = ["search", "continueReading", "categories", "featured", "hotStories", "ageGroups"]
    if [x["key"] for x in layout["sections"]] == defaults and all(x["enabled"] for x in layout["sections"]):
        by_key = {x["key"]: x for x in layout["sections"]}
        by_key["featured"]["title"] = "🌟 本周精选"
        by_key["ageGroups"]["enabled"] = False
        layout["sections"] = [by_key[key] for key in ["search", "featured", "hotStories", "categories", "continueReading", "ageGroups"]]
        call("PUT", "/admin/app-config/home-layout", layout, token)
        print("已配置演示首页：精选提前、年龄推荐隐藏")
    else:
        print("首页模块已有自定义设置，未覆盖")


if __name__ == "__main__":
    main()
