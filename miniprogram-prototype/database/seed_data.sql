-- ================================================
-- 测试数据初始化
-- ================================================

-- 1. 插入测试汉字数据
INSERT INTO characters (char, pinyin, meaning, hsk_level, strokes, radical, story_count) VALUES
('草', 'cǎo', 'grass', 1, 9, '艹', 5),
('种', 'zhòng', 'plant/seed', 1, 9, '禾', 3),
('花', 'huā', 'flower', 1, 7, '艹', 4),
('水', 'shuǐ', 'water', 1, 4, '水', 6),
('鱼', 'yú', 'fish', 1, 8, '鱼', 2),
('树', 'shù', 'tree', 1, 9, '木', 3),
('星', 'xīng', 'star', 1, 9, '日', 2),
('月', 'yuè', 'moon', 1, 4, '月', 2),
('厨', 'chú', 'kitchen', 2, 12, '厂', 1),
('房', 'fáng', 'room/house', 1, 8, '户', 3),
('奶', 'nǎi', 'milk/grandma', 1, 5, '女', 2),
('爱', 'ài', 'love', 1, 10, '爫', 4),
('看', 'kàn', 'see/look', 1, 9, '目', 3),
('听', 'tīng', 'listen', 1, 7, '耳', 2),
('学', 'xué', 'learn/study', 1, 8, '子', 5);

-- 2. 插入测试绘本数据
INSERT INTO stories (
    title_zh, title_en, style, scene, character,
    age_min, age_max, total_pages, theme, tags,
    summary_zh, summary_en, core_value
) VALUES
(
    '种子的发现',
    'Seed Discovery',
    'clay',
    'meadow',
    'yueyue',
    4,
    6,
    3,
    'growth',
    ARRAY['nature', 'patience', 'science'],
    '悦悦在草地上发现了一颗种子，小心地把它种到土里，种子长成了小苗。这个故事教会我们耐心和关爱能让生命成长。',
    'Yueyue found a seed on the meadow, carefully planted it in the soil, and the seed grew into a sprout. This story teaches us that patience and care help life grow.',
    '耐心和关爱能让生命成长'
),
(
    '池塘的秘密',
    'Pond Secrets',
    'watercolor',
    'pond',
    'xiaoming',
    5,
    7,
    5,
    'discovery',
    ARRAY['nature', 'observation', 'science'],
    '小明在池塘边观察小鱼和水草，发现了许多有趣的自然现象。',
    'Xiaoming observes fish and water plants by the pond, discovering many interesting natural phenomena.',
    '细心观察能发现自然的奥秘'
),
(
    '星空下的梦',
    'Dreams Under Stars',
    'dreamy',
    'stars',
    'meimei',
    4,
    6,
    3,
    'imagination',
    ARRAY['night', 'dream', 'creativity'],
    '美美在星空下仰望天空，想象自己飞向星星。',
    'Meimei looks up at the starry sky, imagining herself flying towards the stars.',
    '想象力让梦想起飞'
),
(
    '奶奶的厨房',
    "Grandma's Kitchen",
    'nianhua',
    'kitchen',
    'yueyue',
    5,
    8,
    5,
    'family',
    ARRAY['family', 'food', 'culture'],
    '悦悦和奶奶一起在厨房做饭，学习中国传统美食。',
    'Yueyue cooks with grandma in the kitchen, learning traditional Chinese cuisine.',
    '家庭温暖和文化传承'
),
(
    '森林探险',
    'Forest Adventure',
    'storybook',
    'forest',
    'xiaoming',
    6,
    9,
    7,
    'courage',
    ARRAY['adventure', 'nature', 'courage'],
    '小明在森林里探险，遇到了许多有趣的动物和植物。',
    'Xiaoming explores the forest and encounters many interesting animals and plants.',
    '勇敢探索世界'
);

-- 3. 插入测试页面数据 - 种子的发现（3页）
INSERT INTO pages (
    story_id, page_num, story_zh, story_en, pinyin,
    learning_char, learning_pinyin, learning_meaning,
    image_url, audio_zh_url, audio_en_url
) VALUES
(
    1, 1,
    '悦悦在草地上发现了一颗小种子。',
    'Yueyue found a tiny seed on the meadow.',
    'Yuèyuè zài cǎodì shàng fāxiànle yī kē xiǎo zhǒngzi.',
    '草', 'cǎo', 'grass',
    'https://cdn.example.com/images/clay-meadow-yueyue-page1.jpg',
    'https://cdn.example.com/audio/clay-meadow-yueyue-page1-zh.mp3',
    'https://cdn.example.com/audio/clay-meadow-yueyue-page1-en.mp3'
),
(
    1, 2,
    '悦悦小心地种下种子。',
    'Yueyue carefully plants the seed.',
    'Yuèyuè xiǎoxīn de zhòngxià zhǒngzi.',
    '种', 'zhòng', 'plant/sow',
    'https://cdn.example.com/images/clay-meadow-yueyue-page2.jpg',
    'https://cdn.example.com/audio/clay-meadow-yueyue-page2-zh.mp3',
    'https://cdn.example.com/audio/clay-meadow-yueyue-page2-en.mp3'
),
(
    1, 3,
    '种子长成了小苗。',
    'The seed grew into a small sprout.',
    'Zhǒngzi zhǎngchéngle xiǎo miáo.',
    '花', 'huā', 'flower',
    'https://cdn.example.com/images/clay-meadow-yueyue-page3.jpg',
    'https://cdn.example.com/audio/clay-meadow-yueyue-page3-zh.mp3',
    'https://cdn.example.com/audio/clay-meadow-yueyue-page3-en.mp3'
);

-- 4. 插入故事-汉字关联
INSERT INTO story_characters (story_id, character_id, page_num) VALUES
(1, 1, 1),  -- 草
(1, 2, 2),  -- 种
(1, 3, 3);  -- 花

-- 5. 插入测试用户（可选，用于测试）
INSERT INTO users (openid, nickname, avatar_url, age) VALUES
('test_openid_001', '测试家长A', 'https://cdn.example.com/avatars/default.jpg', 5),
('test_openid_002', '测试家长B', 'https://cdn.example.com/avatars/default2.jpg', 6);

-- 6. 插入测试收藏（可选）
INSERT INTO user_favorites (user_id, story_id) VALUES
(1, 1),
(1, 2),
(2, 1);

-- 7. 插入测试阅读历史（可选）
INSERT INTO user_reading_history (user_id, story_id, last_page, read_count, total_duration) VALUES
(1, 1, 3, 2, 180),
(1, 2, 2, 1, 120),
(2, 1, 1, 1, 60);

-- 8. 插入测试学习进度（可选）
INSERT INTO user_learning_progress (user_id, character_id, review_count, mastery_level) VALUES
(1, 1, 3, 4),  -- 草
(1, 2, 2, 3),  -- 种
(1, 3, 1, 2);  -- 花

-- 完成
SELECT '测试数据初始化完成！' AS status;
SELECT COUNT(*) AS story_count FROM stories;
SELECT COUNT(*) AS page_count FROM pages;
SELECT COUNT(*) AS character_count FROM characters;
