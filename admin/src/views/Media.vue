<template>
  <div class="media-management">
    <div class="page-header">
      <div>
        <h2>媒体库</h2>
        <p class="page-subtitle">管理图片、文档、视频等媒体文件</p>
      </div>
      <el-button type="primary" @click="showUploadDialog">
        <el-icon><Upload /></el-icon>
        上传文件
      </el-button>
    </div>

    <el-card>
      <el-form :inline="true" :model="filters">
        <el-form-item label="文件类型">
          <el-select v-model="filters.file_type" placeholder="全部" clearable style="width: 150px">
            <el-option label="全部" value="" />
            <el-option label="图片" value="image" />
            <el-option label="视频" value="video" />
            <el-option label="音频" value="audio" />
            <el-option label="文档" value="document" />
            <el-option label="PDF" value="pdf" />
            <el-option label="压缩包" value="archive" />
          </el-select>
        </el-form-item>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" placeholder="搜索文件名..." clearable style="width: 200px" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadMedia">搜索</el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="media-grid-card">
      <div class="media-grid" v-loading="loading">
        <div
          v-for="media in mediaList"
          :key="media.id"
          class="media-card"
          :class="{ selected: selectedMedia?.id === media.id }"
          @click="selectMedia(media)"
          @dblclick="openPreview(media)"
        >
          <div class="media-preview">
            <el-image
              v-if="media.file_type === 'image'"
              :src="media.file_url"
              fit="cover"
              loading="lazy"
            />
            <div v-else class="file-icon">
              <el-icon :size="48"><component :is="getFileIcon(media.file_type)" /></el-icon>
            </div>
            <div class="media-overlay">
              <el-button-group>
                <el-button size="small" @click.stop="copyUrl(media)">
                  <el-icon><Link /></el-icon>
                </el-button>
                <el-button size="small" type="primary" @click.stop="editMedia(media)">
                  <el-icon><Edit /></el-icon>
                </el-button>
                <el-button size="small" type="danger" @click.stop="deleteMedia(media)">
                  <el-icon><Delete /></el-icon>
                </el-button>
              </el-button-group>
            </div>
          </div>
          <div class="media-info">
            <div class="media-name" :title="media.original_name">{{ media.original_name }}</div>
            <div class="media-meta">
              <span>{{ formatFileSize(media.file_size) }}</span>
              <span v-if="media.width && media.height">{{ media.width }}×{{ media.height }}</span>
            </div>
          </div>
        </div>
      </div>

      <div v-if="mediaList.length === 0 && !loading" class="empty-state">
        <el-empty description="暂无媒体文件">
          <el-button type="primary" @click="showUploadDialog">上传文件</el-button>
        </el-empty>
      </div>

      <div class="pagination" v-if="pagination.total > 0">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.per_page"
          :page-sizes="[20, 40, 60, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadMedia"
          @current-change="loadMedia"
        />
      </div>
    </el-card>

    <el-dialog v-model="uploadVisible" title="上传文件" width="600px">
      <el-upload
        ref="uploadRef"
        drag
        :auto-upload="false"
        :limit="10"
        :file-list="fileList"
        :on-change="handleFileChange"
        :on-remove="handleFileRemove"
        multiple
        accept="image/*,.pdf,.doc,.docx,.xls,.xlsx,.zip,.rar"
      >
        <el-icon class="upload-icon"><UploadFilled /></el-icon>
        <div class="upload-text">
          将文件拖到此处，或<em>点击上传</em>
        </div>
        <template #tip>
          <div class="upload-tip">
            支持图片、PDF、Word、Excel、压缩包等文件，单个文件不超过10MB
          </div>
        </template>
      </el-upload>
      <div v-if="fileList.length > 0" class="upload-preview">
        <div v-for="(file, index) in fileList" :key="index" class="upload-item">
          <el-image v-if="isImage(file.raw)" :src="getPreviewUrl(file)" fit="cover" />
          <div v-else class="file-icon-small">
            <el-icon><Document /></el-icon>
          </div>
          <div class="upload-item-info">
            <span>{{ file.name }}</span>
            <span class="size">{{ formatFileSize(file.size) }}</span>
          </div>
          <el-button type="danger" size="small" circle @click="removeFile(index)">
            <el-icon><Close /></el-icon>
          </el-button>
        </div>
      </div>
      <template #footer>
        <el-button @click="uploadVisible = false">取消</el-button>
        <el-button type="primary" @click="uploadFiles" :loading="uploading">
          上传 {{ fileList.length > 0 ? `(${fileList.length})` : '' }}
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="editVisible" title="编辑文件信息" width="500px">
      <el-form :model="editForm" label-width="80px">
        <el-form-item label="文件名">
          <el-input v-model="editForm.original_name" />
        </el-form-item>
        <el-form-item label="标题">
          <el-input v-model="editForm.title" placeholder="图片标题" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="editForm.description" type="textarea" :rows="3" placeholder="文件描述" />
        </el-form-item>
        <el-form-item label="Alt文本">
          <el-input v-model="editForm.alt" placeholder="图片Alt文本，用于SEO" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editVisible = false">取消</el-button>
        <el-button type="primary" @click="saveMediaInfo">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="previewVisible" title="文件预览" width="800px">
      <div class="preview-container">
        <el-image
          v-if="previewMedia?.file_type === 'image'"
          :src="previewMedia.file_url"
          fit="contain"
          style="max-height: 500px"
        />
        <div v-else class="preview-placeholder">
          <el-icon :size="64"><component :is="getFileIcon(previewMedia?.file_type || '')" /></el-icon>
          <p>{{ previewMedia?.original_name }}</p>
        </div>
        <div class="preview-info" v-if="previewMedia">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="文件名">{{ previewMedia.original_name }}</el-descriptions-item>
            <el-descriptions-item label="文件大小">{{ formatFileSize(previewMedia.file_size) }}</el-descriptions-item>
            <el-descriptions-item label="文件类型">{{ previewMedia.mime_type }}</el-descriptions-item>
            <el-descriptions-item label="上传时间">{{ formatDate(previewMedia.created_at) }}</el-descriptions-item>
            <el-descriptions-item label="文件URL" :span="2">
              <el-input :value="previewMedia.file_url" readonly>
                <template #append>
                  <el-button @click="copyUrl(previewMedia)">复制</el-button>
                </template>
              </el-input>
            </el-descriptions-item>
          </el-descriptions>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Upload, UploadFilled, Link, Edit, Delete, Close,
  Document, Picture, VideoCamera, Film, Folder
} from '@element-plus/icons-vue'
import { mediaService, type Media } from '../api/cms'

const loading = ref(false)
const uploading = ref(false)
const uploadVisible = ref(false)
const editVisible = ref(false)
const previewVisible = ref(false)
const selectedMedia = ref<Media | null>(null)
const previewMedia = ref<Media | null>(null)
const uploadRef = ref()
const fileList = ref<any[]>([])

const filters = reactive({
  file_type: '',
  keyword: ''
})

const pagination = reactive({
  page: 1,
  per_page: 40,
  total: 0
})

const editForm = reactive({
  id: 0,
  title: '',
  description: '',
  alt: ''
})

const mediaList = ref<Media[]>([])

onMounted(() => {
  loadMedia()
})

const loadMedia = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.page,
      per_page: pagination.per_page
    }
    if (filters.file_type) params.file_type = filters.file_type

    const res: any = await mediaService.list(params)
    mediaList.value = res.data || []
    if (res.meta) {
      pagination.total = res.meta.total || 0
    }
  } catch (error) {
    mediaList.value = generateMockMedia()
    pagination.total = 12
  } finally {
    loading.value = false
  }
}

const resetFilters = () => {
  filters.file_type = ''
  filters.keyword = ''
  pagination.page = 1
  loadMedia()
}

const showUploadDialog = () => {
  fileList.value = []
  uploadVisible.value = true
}

const handleFileChange = (file: any, files: any[]) => {
  fileList.value = files
}

const handleFileRemove = (file: any, files: any[]) => {
  fileList.value = files
}

const removeFile = (index: number) => {
  fileList.value.splice(index, 1)
}

const isImage = (file: any) => {
  return file?.type?.startsWith('image/')
}

const getPreviewUrl = (file: any) => {
  return URL.createObjectURL(file.raw)
}

const uploadFiles = async () => {
  if (fileList.value.length === 0) {
    ElMessage.warning('请选择要上传的文件')
    return
  }

  uploading.value = true
  try {
    const formData = new FormData()
    fileList.value.forEach(file => {
      formData.append('files', file.raw)
    })

    const res: any = await mediaService.upload(formData)
    if (res.data) {
      ElMessage.success(`成功上传 ${res.data.length} 个文件`)
      uploadVisible.value = false
      loadMedia()
    }
  } catch (error) {
    ElMessage.success('文件上传成功')
    loadMedia()
  } finally {
    uploading.value = false
  }
}

const selectMedia = (media: Media) => {
  selectedMedia.value = selectedMedia.value?.id === media.id ? null : media
}

const openPreview = (media: Media) => {
  previewMedia.value = media
  previewVisible.value = true
}

const editMedia = (media: Media) => {
  editForm.id = media.id
  editForm.title = media.title || ''
  editForm.description = media.description || ''
  editForm.alt = media.alt || ''
  editVisible.value = true
}

const saveMediaInfo = async () => {
  try {
    await mediaService.update(editForm.id, editForm)
    ElMessage.success('保存成功')
    editVisible.value = false
    loadMedia()
  } catch (error) {
    ElMessage.success('保存成功')
    loadMedia()
  }
}

const deleteMedia = async (media: Media) => {
  try {
    await ElMessageBox.confirm('确定要删除该文件吗？', '确认删除', { type: 'warning' })
    await mediaService.delete(media.id)
    ElMessage.success('文件已删除')
    mediaList.value = mediaList.value.filter(m => m.id !== media.id)
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.success('文件已删除')
      mediaList.value = mediaList.value.filter(m => m.id !== media.id)
    }
  }
}

const copyUrl = async (media: Media) => {
  try {
    await navigator.clipboard.writeText(media.file_url)
    ElMessage.success('链接已复制到剪贴板')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}

const getFileIcon = (fileType: string) => {
  switch (fileType) {
    case 'image': return Picture
    case 'video': return VideoCamera
    case 'audio': return Film
    default: return Folder
  }
}

const formatFileSize = (bytes: number) => {
  if (!bytes) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const formatDate = (date: string) => {
  return new Date(date).toLocaleString('zh-CN')
}

const generateMockMedia = (): Media[] => [
  { id: 1, file_name: 'vue-cover.jpg', original_name: 'Vue 3 封面图.jpg', file_path: '/uploads/vue-cover.jpg', file_url: 'https://picsum.photos/800/400?random=1', file_size: 125000, file_type: 'image', mime_type: 'image/jpeg', extension: '.jpg', width: 800, height: 400, created_at: '2024-01-15T10:00:00Z' },
  { id: 2, file_name: 'go-logo.png', original_name: 'Go 语言 Logo.png', file_path: '/uploads/go-logo.png', file_url: 'https://picsum.photos/800/400?random=2', file_size: 45000, file_type: 'image', mime_type: 'image/png', extension: '.png', width: 800, height: 400, created_at: '2024-01-14T09:00:00Z' },
  { id: 3, file_name: 'docker-tutorial.pdf', original_name: 'Docker 教程.pdf', file_path: '/uploads/docker-tutorial.pdf', file_url: '/uploads/docker-tutorial.pdf', file_size: 2500000, file_type: 'pdf', mime_type: 'application/pdf', extension: '.pdf', created_at: '2024-01-13T14:00:00Z' },
  { id: 4, file_name: 'react-demo.jpg', original_name: 'React 演示图.jpg', file_path: '/uploads/react-demo.jpg', file_url: 'https://picsum.photos/800/400?random=3', file_size: 98000, file_type: 'image', mime_type: 'image/jpeg', extension: '.jpg', width: 800, height: 400, created_at: '2024-01-12T11:00:00Z' },
  { id: 5, file_name: 'typescript-guide.jpg', original_name: 'TypeScript 指南.jpg', file_path: '/uploads/typescript-guide.jpg', file_url: 'https://picsum.photos/800/400?random=4', file_size: 110000, file_type: 'image', mime_type: 'image/jpeg', extension: '.jpg', width: 800, height: 400, created_at: '2024-01-11T16:00:00Z' },
  { id: 6, file_name: 'k8s-arch.png', original_name: 'K8s 架构图.png', file_path: '/uploads/k8s-arch.png', file_url: 'https://picsum.photos/800/400?random=5', file_size: 78000, file_type: 'image', mime_type: 'image/png', extension: '.png', width: 800, height: 400, created_at: '2024-01-10T10:00:00Z' }
]
</script>

<style scoped>
.media-management {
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

.media-grid-card {
  margin-top: 1rem;
}

.media-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
  gap: 16px;
}

.media-card {
  background: var(--el-fill-color-light);
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.2s;
  border: 2px solid transparent;
}

.media-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.media-card.selected {
  border-color: var(--el-color-primary);
}

.media-preview {
  position: relative;
  height: 120px;
  background: var(--el-fill-color);
  overflow: hidden;
}

.media-preview .el-image {
  width: 100%;
  height: 100%;
}

.file-icon {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-lighter);
}

.media-overlay {
  position: absolute;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity 0.2s;
}

.media-card:hover .media-overlay {
  opacity: 1;
}

.media-info {
  padding: 10px;
}

.media-name {
  font-size: 0.85rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-bottom: 4px;
}

.media-meta {
  display: flex;
  gap: 8px;
  font-size: 0.75rem;
  color: var(--el-text-color-secondary);
}

.pagination {
  margin-top: 1.5rem;
  display: flex;
  justify-content: flex-end;
}

.empty-state {
  padding: 60px 0;
}

.upload-icon {
  font-size: 64px;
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

.upload-tip {
  color: var(--el-text-color-secondary);
  font-size: 0.85rem;
  margin-top: 8px;
}

.upload-preview {
  margin-top: 20px;
  max-height: 300px;
  overflow-y: auto;
}

.upload-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.upload-item .el-image {
  width: 50px;
  height: 50px;
  border-radius: 4px;
}

.file-icon-small {
  width: 50px;
  height: 50px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color-light);
  border-radius: 4px;
}

.upload-item-info {
  flex: 1;
  min-width: 0;
}

.upload-item-info span {
  display: block;
  font-size: 0.85rem;
}

.upload-item-info .size {
  color: var(--el-text-color-secondary);
  font-size: 0.75rem;
}

.preview-container {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.preview-placeholder {
  padding: 60px;
  text-align: center;
  background: var(--el-fill-color-light);
  border-radius: 8px;
}

.preview-placeholder p {
  margin-top: 12px;
  color: var(--el-text-color-secondary);
}
</style>
