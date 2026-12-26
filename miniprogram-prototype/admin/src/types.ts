export type Role = 'owner' | 'editor' | 'reviewer' | 'support' | 'analyst'

export interface AdminUser {
  id: string
  name: string
  role: Role
  permissions: string[]
}

export interface Session {
  accessToken: string
  refreshToken: string
  user: AdminUser
}

export interface ApiEnvelope<T> {
  data: T
  requestId?: string
  pagination?: { page: number; pageSize: number; total: number; totalPages: number }
}

export interface FieldIssue { field: string; code: string; message: string }
export interface PublishCheck { canPublish: boolean; errors: FieldIssue[]; warnings: FieldIssue[] }

export interface StoryPage {
  id: string
  pageNum: number
  storyZh: string
  storyEn: string
  pinyin: string
  learningChar: string
  learningPinyin: string
  learningMeaning: string
  imagePrompt: string
  imageAssetId: string | null
  imageUrl: string
  audioZhAssetId: string | null
  audioZhUrl: string
  audioEnAssetId: string | null
  audioEnUrl: string
}

export interface Story {
  id: string
  revision: number
  status: 'draft' | 'published' | 'unpublished' | 'archived'
  titleZh: string
  titleEn: string
  coverAssetId: string | null
  coverUrl: string
  summaryImageAssetId: string | null
  summaryImageUrl: string
  styleCode: string
  sceneCode: string
  ageMin: number
  ageMax: number
  theme: string
  tags: string[]
  summaryZh: string
  summaryEn: string
  coreValue: string
  pageCount: number
  favoriteCount: number
  completionCount?: number
  viewCount: number
  createdAt: string
  updatedAt: string
  publishedAt: string | null
  pages?: StoryPage[]
  publishCheck?: PublishCheck
}

export interface Asset { id: string; type: 'image' | 'audio'; url: string; name: string; mime: string; size: number; createdAt: string }
export interface Taxonomy { id: string; kind: string; code: string; nameZh: string; nameEn: string; icon: string; color: string; enabled: boolean; sortOrder: number }
export interface Taxonomies { styles: Taxonomy[]; scenes: Taxonomy[]; characters: Taxonomy[]; ageGroups: Taxonomy[] }
export interface FeaturedStory { storyId: string; sortOrder: number }

export interface MiniUser { id: string; nickname: string; avatarUrl: string; age: number; createdAt: string; lastLoginAt: string | null }
export interface MiniUserDetail { user: MiniUser; readingCount: number; completedCount: number; favoriteCount: number; learnedCharacters: number }
export interface UserReading { storyId: string; titleZh: string; lastPage: number; readCount: number; lastReadAt: string; completedAt: string | null }
export interface UserFavorite { storyId: string; titleZh: string; coverUrl: string; status: string; createdAt: string }

export interface AppSection { key: string; title: string; icon: string; enabled: boolean }
export interface TabBarItem { pagePath: string; text: string; icon: string; linkUrl: string; enabled: boolean }
export interface TabBarConfig { backgroundColor: string; color: string; selectedColor: string; items: TabBarItem[] }
export interface HomeLayoutConfig { sections: AppSection[] }
export interface LearningLayoutConfig { sections: AppSection[]; dailyTip: string }
export interface ProfileItem { key: string; title: string; icon: string; linkUrl: string; enabled: boolean }
export interface ProfileLayoutConfig { sections: AppSection[]; quickActions: ProfileItem[]; menuItems: ProfileItem[]; versionText: string; contactText: string; aboutText: string }
