"""Create a repeatable, visible local data set for miniapp browsing tests.

Run from backend/: python3 scripts/seed_bulk_demo.py
Requires the original seed_demo.py story, Pillow, and the local .env.
"""

import argparse
import colorsys
import io
import urllib.parse

from PIL import Image, ImageDraw

import seed_demo as demo


HEROES = [
    ("小兔", "rabbit"), ("小猫", "cat"), ("小熊", "bear"), ("小鸟", "bird"),
    ("小鱼", "fish"), ("小狐狸", "fox"), ("小鹿", "deer"), ("小狗", "dog"),
]
SCENES = [
    ("森林", "forest", "test-forest"), ("池塘", "pond", "test-pond"),
    ("星空", "starry sky", "test-stars"), ("草地", "meadow", "demo-meadow"),
    ("山谷", "valley", "test-valley"), ("海边", "beach", "test-beach"),
]
STYLES = [
    ("demo-watercolor", "水彩"), ("test-paper", "剪纸"), ("test-ink", "水墨"),
]
AGES = [(3, 4), (5, 6), (7, 8), (9, 12)]
CHARS = [
    ("森", "sēn", "forest"), ("林", "lín", "woods"), ("星", "xīng", "star"),
    ("月", "yuè", "moon"), ("河", "hé", "river"), ("海", "hǎi", "sea"),
    ("花", "huā", "flower"), ("草", "cǎo", "grass"), ("鸟", "niǎo", "bird"),
    ("鱼", "yú", "fish"), ("兔", "tù", "rabbit"), ("猫", "māo", "cat"),
    ("狗", "gǒu", "dog"), ("熊", "xióng", "bear"), ("风", "fēng", "wind"),
    ("云", "yún", "cloud"), ("雪", "xuě", "snow"), ("春", "chūn", "spring"),
    ("夏", "xià", "summer"), ("秋", "qiū", "autumn"), ("冬", "dōng", "winter"),
    ("山", "shān", "mountain"), ("石", "shí", "stone"), ("桥", "qiáo", "bridge"),
    ("船", "chuán", "boat"), ("家", "jiā", "home"), ("书", "shū", "book"),
    ("灯", "dēng", "lamp"), ("梦", "mèng", "dream"), ("笑", "xiào", "smile"),
    ("友", "yǒu", "friend"), ("日", "rì", "sun"), ("水", "shuǐ", "water"),
    ("木", "mù", "tree"), ("火", "huǒ", "fire"), ("土", "tǔ", "soil"),
]


def artwork(index):
    hue = (index * 0.61803398875) % 1
    sky = tuple(round(channel * 255) for channel in colorsys.hsv_to_rgb(hue, 0.42, 0.95))
    ground = tuple(round(channel * 255) for channel in colorsys.hsv_to_rgb((hue + 0.12) % 1, 0.26, 0.98))
    leaf = tuple(round(channel * 255) for channel in colorsys.hsv_to_rgb((hue + 0.34) % 1, 0.55, 0.70))
    image = Image.new("RGB", (960, 720), ground)
    draw = ImageDraw.Draw(image)
    draw.rectangle((0, 0, 960, 470), fill=sky)
    draw.ellipse((720, 65, 865, 210), fill=(255, 246, 195))
    draw.ellipse((-110, 430, 550, 900), fill=ground)
    draw.ellipse((360, 440, 1050, 900), fill=leaf)
    for offset in range(4):
        x = 110 + offset * 210 + (index % 3) * 16
        y = 385 - (offset % 2) * 55
        draw.rectangle((x, y, x + 22, y + 210), fill=(79, 103, 75))
        draw.ellipse((x - 56, y - 85, x + 78, y + 55), fill=leaf)
    output = io.BytesIO()
    image.save(output, format="PNG")
    return output.getvalue()


def title(index):
    hero = HEROES[(index - 1) // len(SCENES) % len(HEROES)][0]
    scene = SCENES[(index - 1) % len(SCENES)][0]
    return f"【批量测试 {index:03d}】{hero}的{scene}发现"


def page_data(index, page_num, cover_id, fallback_images):
    hero_zh, hero_en = HEROES[(index - 1) // len(SCENES) % len(HEROES)]
    scene_zh, scene_en, _ = SCENES[(index - 1) % len(SCENES)]
    lines = [
        (f"{hero_zh}来到{scene_zh}，准备寻找今天的惊喜。", f"The little {hero_en} came to the {scene_en} to look for a surprise."),
        (f"一路上，{hero_zh}遇见了几位新朋友。", f"Along the way, the little {hero_en} met some new friends."),
        (f"大家一起观察{scene_zh}里有趣的事物。", f"Together they explored interesting things in the {scene_en}."),
        (f"{hero_zh}勇敢地尝试，学会了一件新本领。", f"The little {hero_en} tried bravely and learned something new."),
        (f"天黑前，{hero_zh}带着美好的回忆回家了。", f"Before dark, the little {hero_en} went home with happy memories."),
    ]
    char, pinyin, meaning = CHARS[((index - 1) * 5 + page_num - 1) % len(CHARS)]
    zh, en = lines[page_num - 1]
    return {
        "storyZh": zh, "storyEn": en,
        "imageAssetId": fallback_images[(page_num - 1) % len(fallback_images)] or cover_id,
        "learningChar": char, "learningPinyin": pinyin, "learningMeaning": meaning,
    }


def ensure_taxonomies(token):
    current = demo.call("GET", "/admin/taxonomies", token=token)
    specs = [("styles", code, name) for code, name in STYLES]
    specs += [("scenes", code, name) for name, _, code in SCENES]
    specs += [("age-groups", f"{low}-{high}", f"{low}-{high}岁") for low, high in AGES]
    for kind, code, name in specs:
        key = "ageGroups" if kind == "age-groups" else kind
        if any(item["code"] == code for item in current[key]):
            continue
        demo.call("POST", f"/admin/taxonomies/{kind}", {
            "code": code, "nameZh": name, "icon": "📚", "color": "#E7F2DE",
            "enabled": True, "sortOrder": 20,
        }, token)


def all_existing(token):
    stories = []
    for page in range(1, 10):
        batch = demo.call("GET", f"/admin/stories?q={urllib.parse.quote('【批量测试')}&page={page}&pageSize=100", token=token)
        stories.extend(batch)
        if len(batch) < 100:
            break
    return {story["titleZh"]: story for story in stories}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--count", type=int, default=100, help="number of visible stories to ensure (1-200)")
    args = parser.parse_args()
    if not 1 <= args.count <= 200:
        parser.error("--count must be between 1 and 200")
    if urllib.parse.urlparse(demo.BASE).hostname not in {"localhost", "127.0.0.1"}:
        raise RuntimeError("批量测试数据只允许写入本机 API")
    env = demo.read_env()
    login = demo.call("POST", "/admin/auth/login", {
        "account": env["ADMIN_BOOTSTRAP_ACCOUNT"], "password": env["ADMIN_BOOTSTRAP_PASSWORD"],
    })
    token = login["accessToken"]
    original = demo.call("GET", "/admin/stories?q=" + urllib.parse.quote(demo.TITLE), token=token)
    source = next((story for story in original if story["titleZh"] == demo.TITLE), None)
    if not source:
        raise RuntimeError("请先运行 python3 scripts/seed_demo.py 准备基础插图")
    source = demo.call("GET", f"/admin/stories/{source['id']}", token=token)
    fallback_images = [page["imageAssetId"] for page in source["pages"] if page.get("imageAssetId")]
    if not source.get("coverAssetId") or not fallback_images:
        raise RuntimeError("基础演示绘本缺少插图素材")
    ensure_taxonomies(token)
    existing = all_existing(token)
    created = resumed = skipped = 0
    for index in range(1, args.count + 1):
        name = title(index)
        story = existing.get(name)
        if story and story["status"] == "published":
            skipped += 1
            continue
        if story:
            story = demo.call("GET", f"/admin/stories/{story['id']}", token=token)
            resumed += 1
        else:
            hero_en = HEROES[(index - 1) // len(SCENES) % len(HEROES)][1]
            scene_zh, scene_en, scene_code = SCENES[(index - 1) % len(SCENES)]
            age_min, age_max = AGES[(index - 1) % len(AGES)]
            cover = demo.upload_bytes(token, f"bulk-{index:03d}.png", "image", "image/png", artwork(index))
            story = demo.call("POST", "/admin/stories", {
                "titleZh": name, "titleEn": f"The Little {hero_en} in the {scene_en}",
                "coverAssetId": cover["id"], "summaryImageAssetId": source.get("summaryImageAssetId"),
                "styleCode": STYLES[(index - 1) % len(STYLES)][0], "sceneCode": scene_code,
                "ageMin": age_min, "ageMax": age_max,
                "tags": ["批量测试", scene_zh],
                "summaryZh": f"在{scene_zh}里，朋友们一起观察、尝试，度过了快乐的一天。",
                "summaryEn": f"In the {scene_en}, the friends explored and enjoyed a happy day.",
            }, token)
            created += 1
        if story["status"] not in {"draft", "unpublished"}:
            raise RuntimeError(f"无法继续处理 {name}: {story['status']}")
        story_id, revision = story["id"], story["revision"]
        for page_num in range(story.get("pageCount", 0) + 1, 6):
            page = demo.call("POST", f"/admin/stories/{story_id}/pages",
                             page_data(index, page_num, story["coverAssetId"], fallback_images),
                             token, match=revision)
            revision = page["revision"]
        demo.call("POST", f"/admin/stories/{story_id}/publish", {}, token, match=revision)
        if index % 8 == 0 or index == args.count:
            print(f"已处理 {index}/{args.count} 本")
    print(f"批量测试完成：新增 {created} 本，续建 {resumed} 本，跳过 {skipped} 本；每本 5 页。")


if __name__ == "__main__":
    main()
