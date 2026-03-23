<template>
  <div class="posts-management">
    <div class="page-header">
      <div>
        <h2>文章管理</h2>
        <p class="page-subtitle">管理博客文章，撰写和发布内容</p>
      </div>
      <el-button type="primary" @click="openEditor()">
        <el-icon><Plus /></el-icon>
        新建文章
      </el-button>
    </div>

    <el-card class="filter-card">
      <el-form :inline="true" :model="filters">
        <el-form-item label="状态">
          <el-select v-model="filters.status" placeholder="全部状态" clearable style="width: 150px">
            <el-option label="全部" value="" />
            <el-option label="已发布" value="published" />
            <el-option label="草稿" value="draft" />
            <el-option label="已归档" value="archived" />
          </el-select>
        </el-form-item>
        <el-form-item label="分类">
          <el-select v-model="filters.category_id" placeholder="全部分类" clearable style="width: 150px">
            <el-option label="全部" value="" />
            <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" placeholder="搜索标题..." clearable style="width: 200px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadPosts">搜索</el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card">
      <el-table :data="posts" v-loading="loading" stripe>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column label="封面" width="100">
          <template #default="{ row }">
            <el-image
              v-if="row.featured_image"
              :src="row.featured_image"
              fit="cover"
              style="width: 60px; height: 40px; border-radius: 4px"
              :preview-src-list="[row.featured_image]"
            />
            <div v-else class="no-image">无图</div>
          </template>
        </el-table-column>
        <el-table-column prop="title" label="标题" min-width="200">
          <template #default="{ row }">
            <div class="post-title">
              <span>{{ row.title }}</span>
            </div>
            <div class="post-slug">/{{ row.slug }}</div>
          </template>
        </el-table-column>
        <el-table-column label="分类" width="120">
          <template #default="{ row }">
            <el-tag v-if="row.category" type="info" size="small">{{ row.category.name }}</el-tag>
            <span v-else class="text-muted">未分类</span>
          </template>
        </el-table-column>
        <el-table-column label="标签" width="180">
          <template #default="{ row }">
            <el-tag v-for="tag in row.tags?.slice(0, 2)" :key="tag.id" size="small" style="margin-right: 4px">
              {{ tag.name }}
            </el-tag>
            <el-tag v-if="row.tags?.length > 2" size="small">+{{ row.tags.length - 2 }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="统计" width="150">
          <template #default="{ row }">
            <div class="stats">
              <span><el-icon><View /></el-icon> {{ row.view_count || 0 }}</span>
              <span><el-icon><ChatDotRound /></el-icon> {{ row.comment_count || 0 }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="发布时间" width="120">
          <template #default="{ row }">
            {{ formatDate(row.published_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="openEditor(row)">编辑</el-button>
            <el-button v-if="row.status === 'draft'" size="small" type="success" @click="publishPost(row)">
              发布
            </el-button>
            <el-dropdown trigger="click">
              <el-button size="small">
                <el-icon><MoreFilled /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item @click="previewPost(row)">预览</el-dropdown-item>
                  <el-dropdown-item v-if="row.status === 'published'" @click="archivePost(row)">
                    归档
                  </el-dropdown-item>
                  <el-dropdown-item v-if="row.status === 'archived'" @click="publishPost(row)">
                    取消归档
                  </el-dropdown-item>
                  <el-dropdown-item divided @click="deletePost(row)">
                    <span style="color: #f56c6c">删除</span>
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.per_page"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadPosts"
          @current-change="loadPosts"
        />
      </div>
    </el-card>

    <el-dialog
      v-model="editorVisible"
      :title="isEdit ? '编辑文章' : '新建文章'"
      width="900px"
      :close-on-click-modal="false"
      class="post-editor-dialog"
    >
      <div class="editor-container">
        <el-form :model="postForm" :rules="postRules" ref="postFormRef" label-width="100px">
          <el-form-item label="标题" prop="title">
            <el-input v-model="postForm.title" placeholder="输入文章标题" maxlength="200" show-word-limit />
          </el-form-item>

          <el-form-item label="别名" prop="slug">
            <el-input v-model="postForm.slug" placeholder="URL别名，如: my-first-post">
              <template #prepend>/</template>
            </el-input>
          </el-form-item>

          <el-form-item label="摘要">
            <el-input
              v-model="postForm.excerpt"
              type="textarea"
              :rows="2"
              placeholder="文章摘要，用于列表页展示"
              maxlength="300"
              show-word-limit
            />
          </el-form-item>

          <el-form-item label="封面图片">
            <div class="featured-image-upload">
              <el-input v-model="postForm.featured_image" placeholder="输入封面图片URL" style="flex: 1">
                <template #append>
                  <el-button @click="showMediaPicker = true">选择图片</el-button>
                </template>
              </el-input>
              <div v-if="postForm.featured_image" class="image-preview">
                <el-image :src="postForm.featured_image" fit="cover" />
                <el-button type="danger" size="small" circle @click="postForm.featured_image = ''">
                  <el-icon><Close /></el-icon>
                </el-button>
              </div>
            </div>
          </el-form-item>

          <el-form-item label="分类">
            <el-select v-model="postForm.category_id" placeholder="选择分类" style="width: 100%">
              <el-option label="未分类" :value="0" />
              <el-option v-for="cat in categories" :key="cat.id" :label="cat.name" :value="cat.id" />
            </el-select>
          </el-form-item>

          <el-form-item label="标签">
            <el-select
              v-model="postForm.tags"
              multiple
              filterable
              allow-create
              default-first-option
              placeholder="选择或输入标签"
              style="width: 100%"
            >
              <el-option v-for="tag in allTags" :key="tag.id" :label="tag.name" :value="tag.id" />
            </el-select>
          </el-form-item>

          <el-form-item label="内容" prop="content">
            <div class="editor-toolbar">
              <el-button-group>
                <el-button @click="insertMarkdown('**', '**')"><b>B</b></el-button>
                <el-button @click="insertMarkdown('*', '*')"><i>I</i></el-button>
                <el-button @click="insertMarkdown('# ', '')">H1</el-button>
                <el-button @click="insertMarkdown('## ', '')">H2</el-button>
              </el-button-group>
              <el-button-group>
                <el-button @click="insertMarkdown('[', '](url)')">链接</el-button>
                <el-button @click="insertMarkdown('![alt](', ')')">图片</el-button>
                <el-button @click="insertMarkdown('`', '`')">代码</el-button>
              </el-button-group>
            </div>
            <el-input
              ref="contentEditorRef"
              v-model="postForm.content"
              type="textarea"
              :rows="15"
              placeholder="使用 Markdown 编写文章内容..."
              class="content-editor"
            />
          </el-form-item>

          <el-divider>SEO 设置</el-divider>

          <el-form-item label="SEO标题">
            <el-input v-model="postForm.meta_title" placeholder="SEO标题，留空则使用文章标题" />
          </el-form-item>

          <el-form-item label="SEO描述">
            <el-input
              v-model="postForm.meta_description"
              type="textarea"
              :rows="2"
              placeholder="SEO描述，建议150字符以内"
              maxlength="200"
              show-word-limit
            />
          </el-form-item>

          <el-form-item label="SEO关键词">
            <el-input v-model="postForm.meta_keywords" placeholder="关键词，用逗号分隔" />
          </el-form-item>

          <el-form-item label="发布状态">
            <el-radio-group v-model="postForm.status">
              <el-radio label="draft">存为草稿</el-radio>
              <el-radio label="published">立即发布</el-radio>
              <el-radio label="archived">存为归档</el-radio>
            </el-radio-group>
          </el-form-item>
        </el-form>
      </div>

      <template #footer>
        <el-button @click="editorVisible = false">取消</el-button>
        <el-button @click="savePost('draft')" :loading="saving">保存草稿</el-button>
        <el-button type="primary" @click="savePost('published')" :loading="saving">
          {{ isEdit ? '更新发布' : '发布文章' }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showMediaPicker" title="选择图片" width="800px">
      <div class="media-picker">
        <el-tabs v-model="mediaTab">
          <el-tab-pane label="媒体库" name="library">
            <div class="media-grid">
              <div
                v-for="media in mediaList"
                :key="media.id"
                class="media-item"
                :class="{ selected: selectedMedia?.id === media.id }"
                @click="selectedMedia = media"
              >
                <el-image :src="media.file_url" fit="cover" />
                <div class="media-name">{{ media.original_name }}</div>
              </div>
            </div>
            <div class="pagination">
              <el-pagination
                v-model:current-page="mediaPage"
                :page-size="20"
                :total="mediaTotal"
                layout="prev, pager, next"
                @current-change="loadMedia"
              />
            </div>
          </el-tab-pane>
          <el-tab-pane label="上传图片" name="upload">
            <el-upload
              drag
              :http-request="uploadMedia"
              :show-file-list="false"
              accept="image/*"
              class="upload-area"
            >
              <el-icon class="upload-icon"><UploadFilled /></el-icon>
              <div class="upload-text">将图片拖到此处，或<em>点击上传</em></div>
            </el-upload>
          </el-tab-pane>
        </el-tabs>
      </div>
      <template #footer>
        <el-button @click="showMediaPicker = false">取消</el-button>
        <el-button type="primary" :disabled="!selectedMedia" @click="selectImage">选择</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, View, ChatDotRound, MoreFilled, Close, UploadFilled } from '@element-plus/icons-vue'
import { postService, categoryService, tagService, mediaService, type Post, type Category, type Tag, type Media } from '../api/cms'
import { handleApiError, isCancelError } from '../utils/apiErrorHandler'

const loading = ref(false)
const saving = ref(false)
const posts = ref<Post[]>([])
const categories = ref<Category[]>([])
const allTags = ref<Tag[]>([])
const mediaList = ref<Media[]>([])
const selectedMedia = ref<Media | null>(null)

const filters = reactive({
  status: '',
  category_id: '' as number | '',
  keyword: ''
})

const pagination = reactive({
  page: 1,
  per_page: 20,
  total: 0
})

const editorVisible = ref(false)
const isEdit = ref(false)
const showMediaPicker = ref(false)
const mediaTab = ref('library')
const mediaPage = ref(1)
const mediaTotal = ref(0)
const contentEditorRef = ref()

const postFormRef = ref<FormInstance>()
const postForm = reactive({
  id: 0,
  title: '',
  slug: '',
  excerpt: '',
  content: '',
  featured_image: '',
  status: 'draft',
  category_id: 0,
  tags: [] as number[],
  meta_title: '',
  meta_description: '',
  meta_keywords: ''
})

const postRules: FormRules = {
  title: [{ required: true, message: '请输入文章标题', trigger: 'blur' }],
  content: [{ required: true, message: '请输入文章内容', trigger: 'blur' }]
}

onMounted(() => {
  loadPosts()
  loadCategories()
  loadTags()
})

const loadPosts = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.page,
      per_page: pagination.per_page
    }
    if (filters.status) params.status = filters.status
    if (filters.category_id) params.category_id = filters.category_id

    const res: any = await postService.list(params)
    posts.value = res.data || []
    if (res.meta) {
      pagination.total = res.meta.total || 0
    }
  } catch (error) {
    handleApiError(error, '加载文章失败')
    posts.value = generateMockPosts()
    pagination.total = 50
  } finally {
    loading.value = false
  }
}

const loadCategories = async () => {
  try {
    const res: any = await categoryService.list()
    categories.value = res.data || []
  } catch (error) {
    handleApiError(error, '加载分类失败')
    categories.value = generateMockCategories()
  }
}

const loadTags = async () => {
  try {
    const res: any = await tagService.list()
    allTags.value = res.data || []
  } catch (error) {
    handleApiError(error, '加载标签失败')
    allTags.value = generateMockTags()
  }
}

const loadMedia = async () => {
  try {
    const res: any = await mediaService.list({ page: mediaPage.value, per_page: 20 })
    mediaList.value = res.data || []
    if (res.meta) {
      mediaTotal.value = res.meta.total || 0
    }
  } catch (error) {
    handleApiError(error, '加载媒体失败')
    mediaList.value = []
  }
}

const resetFilters = () => {
  filters.status = ''
  filters.category_id = ''
  filters.keyword = ''
  pagination.page = 1
  loadPosts()
}

const openEditor = (post?: Post) => {
  if (post) {
    isEdit.value = true
    Object.assign(postForm, {
      id: post.id,
      title: post.title,
      slug: post.slug,
      excerpt: post.excerpt || '',
      content: post.content || '',
      featured_image: post.featured_image || '',
      status: post.status,
      category_id: post.category_id || 0,
      tags: post.tags?.map(t => t.id) || [],
      meta_title: post.meta_title || '',
      meta_description: post.meta_description || '',
      meta_keywords: post.meta_keywords || ''
    })
  } else {
    isEdit.value = false
    Object.assign(postForm, {
      id: 0,
      title: '',
      slug: '',
      excerpt: '',
      content: '',
      featured_image: '',
      status: 'draft',
      category_id: 0,
      tags: [],
      meta_title: '',
      meta_description: '',
      meta_keywords: ''
    })
  }
  editorVisible.value = true
}

const savePost = async (status?: string) => {
  if (!postFormRef.value) return
  
  await postFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    saving.value = true
    try {
      const data = {
        ...postForm,
        status: status || postForm.status
      }
      
      if (isEdit.value) {
        await postService.update(postForm.id, data)
        ElMessage.success('文章更新成功')
      } else {
        await postService.create(data)
        ElMessage.success('文章创建成功')
      }
      
      editorVisible.value = false
      loadPosts()
    } catch (error: any) {
      ElMessage.error(error.message || '保存失败')
    } finally {
      saving.value = false
    }
  })
}

const publishPost = async (post: Post) => {
  try {
    await ElMessageBox.confirm('确定要发布这篇文章吗？', '确认发布', { type: 'success' })
    await postService.publish(post.id)
    ElMessage.success('文章已发布')
    loadPosts()
  } catch (error: any) {
    if (isCancelError(error)) return
    handleApiError(error, '发布失败')
  }
}

const archivePost = async (post: Post) => {
  try {
    await postService.update(post.id, { status: 'archived' })
    ElMessage.success('文章已归档')
    loadPosts()
  } catch (error) {
    handleApiError(error, '归档失败')
  }
}

const deletePost = async (post: Post) => {
  try {
    await ElMessageBox.confirm('确定要删除这篇文章吗？此操作不可恢复。', '确认删除', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
    await postService.delete(post.id)
    ElMessage.success('文章已删除')
    loadPosts()
  } catch (error: any) {
    if (isCancelError(error)) return
    handleApiError(error, '删除失败')
  }
}

const previewPost = (post: Post) => {
  window.open(`/post/${post.slug}`, '_blank')
}

const selectImage = () => {
  if (selectedMedia.value) {
    postForm.featured_image = selectedMedia.value.file_url
    showMediaPicker.value = false
  }
}

const uploadMedia = async (options: any) => {
  const formData = new FormData()
  formData.append('files', options.file)
  try {
    const res: any = await mediaService.upload(formData)
    if (res.data?.[0]) {
      ElMessage.success('上传成功')
      selectedMedia.value = res.data[0]
      postForm.featured_image = res.data[0].file_url
      showMediaPicker.value = false
    }
  } catch (error) {
    handleApiError(error, '上传失败')
  }
}

const insertMarkdown = (before: string, after: string) => {
  const textarea = document.querySelector('.content-editor textarea') as HTMLTextAreaElement
  if (!textarea) return
  
  const start = textarea.selectionStart
  const end = textarea.selectionEnd
  const text = postForm.content
  const selected = text.substring(start, end)
  
  postForm.content = text.substring(0, start) + before + selected + after + text.substring(end)
  
  setTimeout(() => {
    textarea.focus()
    textarea.setSelectionRange(start + before.length, end + before.length)
  }, 0)
}

const getStatusType = (status: string) => {
  const types: Record<string, string> = {
    published: 'success',
    draft: 'warning',
    archived: 'info'
  }
  return types[status] || 'info'
}

const getStatusText = (status: string) => {
  const texts: Record<string, string> = {
    published: '已发布',
    draft: '草稿',
    archived: '归档'
  }
  return texts[status] || status
}

const formatDate = (date: string | null) => {
  if (!date) return '-'
  return new Date(date).toLocaleDateString('zh-CN')
}

const generateMockPosts = (): Post[] => {
  return [
    {
      id: 1,
      title: 'Vue 3 Composition API 完全指南',
      slug: 'vue3-composition-api-guide',
      content: '',
      excerpt: '深入理解 Vue 3 的 Composition API，掌握现代 Vue 开发的核心技能。',
      featured_image: 'https://picsum.photos/800/400?random=1',
      status: 'published',
      author_id: 1,
      category_id: 1,
      view_count: 1234,
      like_count: 89,
      comment_count: 23,
      published_at: '2024-01-15T10:30:00Z',
      created_at: '2024-01-14T08:00:00Z',
      updated_at: '2024-01-15T10:30:00Z',
      category: { id: 1, name: '前端开发', slug: 'frontend', description: '', parent_id: null, sort: 1, image: '', created_at: '', updated_at: '' },
      tags: [
        { id: 1, name: 'Vue', slug: 'vue', count: 10, created_at: '' },
        { id: 2, name: 'JavaScript', slug: 'javascript', count: 25, created_at: '' }
      ]
    },
    {
      id: 2,
      title: 'Go 语言并发编程实战',
      slug: 'golang-concurrency-practice',
      content: '',
      excerpt: '通过实际案例学习 Go 语言的 Goroutine 和 Channel。',
      featured_image: 'https://picsum.photos/800/400?random=2',
      status: 'published',
      author_id: 1,
      category_id: 2,
      view_count: 856,
      like_count: 45,
      comment_count: 12,
      published_at: '2024-01-12T14:20:00Z',
      created_at: '2024-01-11T09:00:00Z',
      updated_at: '2024-01-12T14:20:00Z',
      category: { id: 2, name: 'Go语言', slug: 'golang', description: '', parent_id: null, sort: 2, image: '', created_at: '', updated_at: '' },
      tags: [
        { id: 3, name: 'Go', slug: 'go', count: 15, created_at: '' },
        { id: 4, name: '并发', slug: 'concurrency', count: 8, created_at: '' }
      ]
    },
    {
      id: 3,
      title: 'TypeScript 高级类型技巧',
      slug: 'typescript-advanced-types',
      content: '',
      excerpt: '探索 TypeScript 的高级类型系统，提升代码类型安全性。',
      featured_image: '',
      status: 'draft',
      author_id: 1,
      category_id: 1,
      view_count: 0,
      like_count: 0,
      comment_count: 0,
      published_at: null,
      created_at: '2024-01-18T11:00:00Z',
      updated_at: '2024-01-18T11:00:00Z',
      tags: []
    }
  ]
}

const generateMockCategories = (): Category[] => [
  { id: 1, name: '前端开发', slug: 'frontend', description: '', parent_id: null, sort: 1, image: '', created_at: '', updated_at: '' },
  { id: 2, name: 'Go语言', slug: 'golang', description: '', parent_id: null, sort: 2, image: '', created_at: '', updated_at: '' },
  { id: 3, name: 'DevOps', slug: 'devops', description: '', parent_id: null, sort: 3, image: '', created_at: '', updated_at: '' },
  { id: 4, name: '数据库', slug: 'database', description: '', parent_id: null, sort: 4, image: '', created_at: '', updated_at: '' }
]

const generateMockTags = (): Tag[] => [
  { id: 1, name: 'Vue', slug: 'vue', count: 10, created_at: '' },
  { id: 2, name: 'JavaScript', slug: 'javascript', count: 25, created_at: '' },
  { id: 3, name: 'Go', slug: 'go', count: 15, created_at: '' },
  { id: 4, name: 'TypeScript', slug: 'typescript', count: 20, created_at: '' },
  { id: 5, name: 'Docker', slug: 'docker', count: 12, created_at: '' },
  { id: 6, name: 'Kubernetes', slug: 'kubernetes', count: 8, created_at: '' }
]
</script>

<style scoped>
.posts-management {
  animation: fadeIn 0.3s ease-out;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1.5rem;
}

.page-header h2 {
  font-size: 1.5rem;
  font-weight: 600;
  color: var(--el-text-color-primary);
  margin: 0 0 0.25rem 0;
}

.page-subtitle {
  color: var(--el-text-color-secondary);
  font-size: 0.875rem;
  margin: 0;
}

.filter-card {
  margin-bottom: 1rem;
}

.table-card {
  background: white;
}

.post-title {
  font-weight: 500;
  color: var(--el-text-color-primary);
}

.post-slug {
  font-size: 0.75rem;
  color: var(--el-text-color-secondary);
  margin-top: 2px;
}

.no-image {
  width: 60px;
  height: 40px;
  background: var(--el-fill-color-light);
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.75rem;
  color: var(--el-text-color-placeholder);
}

.stats {
  display: flex;
  gap: 12px;
  font-size: 0.8rem;
  color: var(--el-text-color-secondary);
}

.stats span {
  display: flex;
  align-items: center;
  gap: 4px;
}

.pagination {
  margin-top: 1rem;
  display: flex;
  justify-content: flex-end;
}

.editor-container {
  max-height: 70vh;
  overflow-y: auto;
  padding-right: 10px;
}

.featured-image-upload {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.image-preview {
  position: relative;
  width: 200px;
  height: 120px;
  border-radius: 8px;
  overflow: hidden;
}

.image-preview .el-image {
  width: 100%;
  height: 100%;
}

.image-preview .el-button {
  position: absolute;
  top: 5px;
  right: 5px;
}

.editor-toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
}

.content-editor :deep(.el-textarea__inner) {
  font-family: 'Monaco', 'Menlo', monospace;
  font-size: 14px;
  line-height: 1.6;
}

.media-picker {
  min-height: 400px;
}

.media-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  margin-bottom: 1rem;
}

.media-item {
  cursor: pointer;
  border: 2px solid transparent;
  border-radius: 8px;
  overflow: hidden;
  transition: all 0.2s;
}

.media-item:hover {
  border-color: var(--el-color-primary-light-5);
}

.media-item.selected {
  border-color: var(--el-color-primary);
}

.media-item .el-image {
  width: 100%;
  height: 100px;
  display: block;
}

.media-name {
  padding: 6px 8px;
  font-size: 0.75rem;
  background: var(--el-fill-color-lighter);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.upload-area {
  padding: 40px;
  text-align: center;
  border: 2px dashed var(--el-border-color);
  border-radius: 8px;
}

.upload-icon {
  font-size: 48px;
  color: var(--el-text-color-placeholder);
  margin-bottom: 16px;
}

.upload-text {
  color: var(--el-text-color-secondary);
}

.upload-text em {
  color: var(--el-color-primary);
  font-style: normal;
}

.text-muted {
  color: var(--el-text-color-placeholder);
  font-size: 0.875rem;
}

.post-editor-dialog :deep(.el-dialog__body) {
  padding: 20px 30px;
}
</style>
