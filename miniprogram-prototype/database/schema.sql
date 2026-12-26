-- ================================================
-- 儿童双语绘本小程序 - 数据库设计
-- 数据库: PostgreSQL 14+
-- 创建日期: 2026-02-02
-- ================================================

-- 删除已存在的表（开发环境，生产环境慎用）
DROP TABLE IF EXISTS user_achievements CASCADE;
DROP TABLE IF EXISTS achievements CASCADE;
DROP TABLE IF EXISTS story_characters CASCADE;
DROP TABLE IF EXISTS user_learning_progress CASCADE;
DROP TABLE IF EXISTS user_reading_history CASCADE;
DROP TABLE IF EXISTS user_favorites CASCADE;
DROP TABLE IF EXISTS characters CASCADE;
DROP TABLE IF EXISTS pages CASCADE;
DROP TABLE IF EXISTS stories CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- ================================================
-- 1. 用户表
-- ================================================
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    openid VARCHAR(64) UNIQUE NOT NULL COMMENT '微信openid',
    unionid VARCHAR(64) COMMENT '微信unionid（可选，用于跨应用）',
    nickname VARCHAR(100) COMMENT '用户昵称',
    avatar_url VARCHAR(500) COMMENT '头像URL',
    age INT COMMENT '孩子年龄',
    created_at TIMESTAMP DEFAULT NOW() COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT NOW() COMMENT '更新时间',
    last_login_at TIMESTAMP COMMENT '最后登录时间'
);

-- 索引
CREATE INDEX idx_users_openid ON users(openid);
CREATE INDEX idx_users_age ON users(age);

-- 注释
COMMENT ON TABLE users IS '用户表';
COMMENT ON COLUMN users.id IS '用户ID';
COMMENT ON COLUMN users.openid IS '微信openid';
COMMENT ON COLUMN users.unionid IS '微信unionid';
COMMENT ON COLUMN users.nickname IS '用户昵称';
COMMENT ON COLUMN users.avatar_url IS '头像URL';
COMMENT ON COLUMN users.age IS '孩子年龄';

-- ================================================
-- 2. 绘本主表
-- ================================================
CREATE TABLE stories (
    id BIGSERIAL PRIMARY KEY,
    title_zh VARCHAR(200) NOT NULL COMMENT '中文标题',
    title_en VARCHAR(200) NOT NULL COMMENT '英文标题',
    style VARCHAR(50) NOT NULL COMMENT '风格: clay/watercolor/nianhua等',
    scene VARCHAR(50) NOT NULL COMMENT '场景: meadow/pond/kitchen等',
    character VARCHAR(50) NOT NULL COMMENT '角色: yueyue/xiaoming等',
    age_min INT NOT NULL COMMENT '最小适龄',
    age_max INT NOT NULL COMMENT '最大适龄',
    total_pages INT NOT NULL COMMENT '总页数 1/3/5/7',
    theme VARCHAR(100) COMMENT '主题: growth/friendship等',
    tags TEXT[] COMMENT '标签数组',
    view_count INT DEFAULT 0 COMMENT '浏览次数',
    favorite_count INT DEFAULT 0 COMMENT '收藏次数',
    summary_zh TEXT COMMENT '故事总结（中文）',
    summary_en TEXT COMMENT '故事总结（英文）',
    core_value VARCHAR(200) COMMENT '核心价值',
    extension_activities JSONB COMMENT '延伸活动建议（JSON数组）',
    created_at TIMESTAMP DEFAULT NOW() COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT NOW() COMMENT '更新时间'
);

-- 索引
CREATE INDEX idx_stories_style ON stories(style);
CREATE INDEX idx_stories_scene ON stories(scene);
CREATE INDEX idx_stories_character ON stories(character);
CREATE INDEX idx_stories_age ON stories(age_min, age_max);
CREATE INDEX idx_stories_tags ON stories USING GIN(tags);
CREATE INDEX idx_stories_theme ON stories(theme);
CREATE INDEX idx_stories_view ON stories(view_count DESC);
CREATE INDEX idx_stories_favorite ON stories(favorite_count DESC);

-- 注释
COMMENT ON TABLE stories IS '绘本主表';
COMMENT ON COLUMN stories.title_zh IS '中文标题';
COMMENT ON COLUMN stories.title_en IS '英文标题';
COMMENT ON COLUMN stories.style IS '视觉风格';
COMMENT ON COLUMN stories.scene IS '场景类型';
COMMENT ON COLUMN stories.total_pages IS '总页数';

-- ================================================
-- 3. 绘本页面表
-- ================================================
CREATE TABLE pages (
    id BIGSERIAL PRIMARY KEY,
    story_id BIGINT NOT NULL REFERENCES stories(id) ON DELETE CASCADE,
    page_num INT NOT NULL COMMENT '页码 1,2,3...',
    story_zh TEXT NOT NULL COMMENT '中文故事文本',
    story_en TEXT NOT NULL COMMENT '英文故事文本',
    pinyin TEXT NOT NULL COMMENT '拼音标注',
    learning_char VARCHAR(10) NOT NULL COMMENT '学习汉字',
    learning_pinyin VARCHAR(20) NOT NULL COMMENT '汉字拼音',
    learning_meaning VARCHAR(100) NOT NULL COMMENT '汉字含义',
    learning_extended JSONB COMMENT '扩展学习内容 {logic/object/social}',
    image_prompt TEXT COMMENT 'AI图片生成提示词',
    image_url VARCHAR(500) COMMENT '图片CDN地址',
    audio_zh_url VARCHAR(500) COMMENT '中文音频URL',
    audio_en_url VARCHAR(500) COMMENT '英文音频URL',
    created_at TIMESTAMP DEFAULT NOW() COMMENT '创建时间'
);

-- 索引
CREATE INDEX idx_pages_story ON pages(story_id);
CREATE UNIQUE INDEX idx_pages_story_num ON pages(story_id, page_num);
CREATE INDEX idx_pages_char ON pages(learning_char);

-- 注释
COMMENT ON TABLE pages IS '绘本页面表';
COMMENT ON COLUMN pages.story_id IS '所属绘本ID';
COMMENT ON COLUMN pages.page_num IS '页码';
COMMENT ON COLUMN pages.story_zh IS '中文故事';
COMMENT ON COLUMN pages.story_en IS '英文故事';
COMMENT ON COLUMN pages.pinyin IS '拼音标注';
COMMENT ON COLUMN pages.learning_char IS '学习汉字';

-- ================================================
-- 4. 汉字库表
-- ================================================
CREATE TABLE characters (
    id BIGSERIAL PRIMARY KEY,
    char VARCHAR(10) UNIQUE NOT NULL COMMENT '汉字',
    pinyin VARCHAR(20) NOT NULL COMMENT '拼音',
    meaning VARCHAR(200) NOT NULL COMMENT '英文含义',
    hsk_level INT COMMENT 'HSK等级 1-6',
    strokes INT COMMENT '笔画数',
    radical VARCHAR(10) COMMENT '部首',
    story_count INT DEFAULT 0 COMMENT '出现在故事数量',
    created_at TIMESTAMP DEFAULT NOW() COMMENT '创建时间'
);

-- 索引
CREATE INDEX idx_characters_char ON characters(char);
CREATE INDEX idx_characters_hsk ON characters(hsk_level);
CREATE INDEX idx_characters_story_count ON characters(story_count DESC);

-- 注释
COMMENT ON TABLE characters IS '汉字库表';
COMMENT ON COLUMN characters.char IS '汉字';
COMMENT ON COLUMN characters.pinyin IS '拼音';
COMMENT ON COLUMN characters.hsk_level IS 'HSK等级';
COMMENT ON COLUMN characters.strokes IS '笔画数';

-- ================================================
-- 5. 用户收藏表
-- ================================================
CREATE TABLE user_favorites (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    story_id BIGINT NOT NULL REFERENCES stories(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW() COMMENT '收藏时间',
    UNIQUE(user_id, story_id)
);

-- 索引
CREATE INDEX idx_favorites_user ON user_favorites(user_id);
CREATE INDEX idx_favorites_story ON user_favorites(story_id);
CREATE INDEX idx_favorites_user_time ON user_favorites(user_id, created_at DESC);

-- 注释
COMMENT ON TABLE user_favorites IS '用户收藏表';

-- ================================================
-- 6. 阅读历史表
-- ================================================
CREATE TABLE user_reading_history (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    story_id BIGINT NOT NULL REFERENCES stories(id) ON DELETE CASCADE,
    last_page INT DEFAULT 1 COMMENT '上次读到第几页',
    read_count INT DEFAULT 1 COMMENT '阅读次数',
    total_duration INT DEFAULT 0 COMMENT '总阅读时长（秒）',
    last_read_at TIMESTAMP DEFAULT NOW() COMMENT '最后阅读时间',
    created_at TIMESTAMP DEFAULT NOW() COMMENT '首次阅读时间'
);

-- 索引
CREATE INDEX idx_history_user ON user_reading_history(user_id);
CREATE INDEX idx_history_story ON user_reading_history(story_id);
CREATE INDEX idx_history_user_time ON user_reading_history(user_id, last_read_at DESC);
CREATE UNIQUE INDEX idx_history_user_story ON user_reading_history(user_id, story_id);

-- 注释
COMMENT ON TABLE user_reading_history IS '阅读历史表';
COMMENT ON COLUMN user_reading_history.last_page IS '上次读到页码';
COMMENT ON COLUMN user_reading_history.read_count IS '阅读次数';

-- ================================================
-- 7. 用户学习进度表
-- ================================================
CREATE TABLE user_learning_progress (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    character_id BIGINT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    learned_at TIMESTAMP DEFAULT NOW() COMMENT '首次学习时间',
    review_count INT DEFAULT 0 COMMENT '复习次数',
    mastery_level INT DEFAULT 1 COMMENT '掌握程度 1-5',
    last_review_at TIMESTAMP COMMENT '最后复习时间',
    UNIQUE(user_id, character_id)
);

-- 索引
CREATE INDEX idx_learning_user ON user_learning_progress(user_id);
CREATE INDEX idx_learning_char ON user_learning_progress(character_id);
CREATE INDEX idx_learning_user_char ON user_learning_progress(user_id, character_id);
CREATE INDEX idx_learning_mastery ON user_learning_progress(user_id, mastery_level DESC);

-- 注释
COMMENT ON TABLE user_learning_progress IS '用户学习进度表';
COMMENT ON COLUMN user_learning_progress.mastery_level IS '掌握程度1-5';
COMMENT ON COLUMN user_learning_progress.review_count IS '复习次数';

-- ================================================
-- 8. 成就系统表
-- ================================================
CREATE TABLE achievements (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(50) UNIQUE NOT NULL COMMENT '成就代码',
    name_zh VARCHAR(100) NOT NULL COMMENT '成就名称（中文）',
    name_en VARCHAR(100) NOT NULL COMMENT '成就名称（英文）',
    description_zh TEXT COMMENT '成就描述（中文）',
    description_en TEXT COMMENT '成就描述（英文）',
    icon_url VARCHAR(500) COMMENT '成就图标URL',
    requirement JSONB NOT NULL COMMENT '达成条件 {"type":"read_count","value":10}',
    category VARCHAR(50) COMMENT '成就类别: reading/learning/collection',
    points INT DEFAULT 0 COMMENT '成就积分',
    created_at TIMESTAMP DEFAULT NOW() COMMENT '创建时间'
);

-- 索引
CREATE INDEX idx_achievements_code ON achievements(code);
CREATE INDEX idx_achievements_category ON achievements(category);

-- 注释
COMMENT ON TABLE achievements IS '成就定义表';
COMMENT ON COLUMN achievements.code IS '成就代码(唯一)';
COMMENT ON COLUMN achievements.requirement IS '达成条件JSON';

-- ================================================
-- 9. 用户成就表
-- ================================================
CREATE TABLE user_achievements (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    achievement_id BIGINT NOT NULL REFERENCES achievements(id) ON DELETE CASCADE,
    unlocked_at TIMESTAMP DEFAULT NOW() COMMENT '解锁时间',
    UNIQUE(user_id, achievement_id)
);

-- 索引
CREATE INDEX idx_user_ach_user ON user_achievements(user_id);
CREATE INDEX idx_user_ach_achievement ON user_achievements(achievement_id);
CREATE INDEX idx_user_ach_time ON user_achievements(user_id, unlocked_at DESC);

-- 注释
COMMENT ON TABLE user_achievements IS '用户已解锁成就表';

-- ================================================
-- 10. 故事-汉字关联表
-- ================================================
CREATE TABLE story_characters (
    story_id BIGINT NOT NULL REFERENCES stories(id) ON DELETE CASCADE,
    character_id BIGINT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    page_num INT COMMENT '在第几页出现',
    PRIMARY KEY (story_id, character_id, page_num)
);

-- 索引
CREATE INDEX idx_story_chars_story ON story_characters(story_id);
CREATE INDEX idx_story_chars_char ON story_characters(character_id);

-- 注释
COMMENT ON TABLE story_characters IS '故事-汉字关联表';
COMMENT ON COLUMN story_characters.page_num IS '出现页码';

-- ================================================
-- 初始化成就数据
-- ================================================
INSERT INTO achievements (code, name_zh, name_en, description_zh, description_en, category, requirement, points) VALUES
('first_read', '初次阅读', 'First Read', '完成第一本绘本阅读', 'Complete your first storybook', 'reading', '{"type":"read_count","value":1}', 10),
('read_10', '阅读达人', 'Reading Master', '累计阅读10本绘本', 'Read 10 storybooks in total', 'reading', '{"type":"read_count","value":10}', 50),
('read_50', '阅读专家', 'Reading Expert', '累计阅读50本绘本', 'Read 50 storybooks in total', 'reading', '{"type":"read_count","value":50}', 200),
('learn_10_chars', '汉字入门', 'Character Beginner', '学会10个汉字', 'Learn 10 Chinese characters', 'learning', '{"type":"char_count","value":10}', 30),
('learn_50_chars', '汉字能手', 'Character Pro', '学会50个汉字', 'Learn 50 Chinese characters', 'learning', '{"type":"char_count","value":50}', 100),
('learn_100_chars', '汉字大师', 'Character Master', '学会100个汉字', 'Learn 100 Chinese characters', 'learning', '{"type":"char_count","value":100}', 300),
('favorite_5', '收藏家', 'Collector', '收藏5本绘本', 'Favorite 5 storybooks', 'collection', '{"type":"favorite_count","value":5}', 20),
('favorite_20', '超级收藏家', 'Super Collector', '收藏20本绘本', 'Favorite 20 storybooks', 'collection', '{"type":"favorite_count","value":20}', 80),
('read_7_days', '坚持阅读', 'Consistent Reader', '连续7天阅读', 'Read for 7 consecutive days', 'reading', '{"type":"consecutive_days","value":7}', 60),
('read_30_days', '阅读习惯养成', 'Reading Habit', '连续30天阅读', 'Read for 30 consecutive days', 'reading', '{"type":"consecutive_days","value":30}', 250);

-- ================================================
-- 全文搜索配置（PostgreSQL）
-- ================================================

-- 启用中文全文搜索扩展
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- 为故事表创建全文搜索索引
CREATE INDEX idx_stories_title_zh_trgm ON stories USING gin (title_zh gin_trgm_ops);
CREATE INDEX idx_stories_title_en_trgm ON stories USING gin (title_en gin_trgm_ops);

-- 为汉字表创建全文搜索索引
CREATE INDEX idx_characters_char_trgm ON characters USING gin (char gin_trgm_ops);
CREATE INDEX idx_characters_pinyin_trgm ON characters USING gin (pinyin gin_trgm_ops);

-- ================================================
-- 触发器：自动更新 updated_at
-- ================================================

-- 创建通用更新时间函数
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 为用户表添加触发器
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- 为绘本表添加触发器
CREATE TRIGGER update_stories_updated_at
    BEFORE UPDATE ON stories
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- ================================================
-- 视图：用户学习统计
-- ================================================

CREATE OR REPLACE VIEW user_learning_stats AS
SELECT
    u.id AS user_id,
    u.nickname,
    COUNT(DISTINCT urh.story_id) AS total_read_stories,
    COUNT(DISTINCT uf.story_id) AS total_favorites,
    COUNT(DISTINCT ulp.character_id) AS total_learned_chars,
    COALESCE(SUM(urh.read_count), 0) AS total_read_count,
    COALESCE(SUM(urh.total_duration), 0) AS total_duration_seconds,
    COUNT(DISTINCT ua.achievement_id) AS total_achievements
FROM users u
LEFT JOIN user_reading_history urh ON u.id = urh.user_id
LEFT JOIN user_favorites uf ON u.id = uf.user_id
LEFT JOIN user_learning_progress ulp ON u.id = ulp.user_id
LEFT JOIN user_achievements ua ON u.id = ua.user_id
GROUP BY u.id, u.nickname;

COMMENT ON VIEW user_learning_stats IS '用户学习统计视图';

-- ================================================
-- 完成
-- ================================================
-- 数据库初始化完成
-- 请运行以下命令导入测试数据：
-- psql -U postgres -d picturebook -f seed_data.sql
