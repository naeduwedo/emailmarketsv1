<template>
  <div class="categories-management">
    <div class="page-header">
      <div>
        <h2>分类管理</h2>
        <p class="page-subtitle">管理博客文章分类，支持多级分类</p>
      </div>
      <el-button type="primary" @click="openEditor()">
        <el-icon><Plus /></el-icon>
        新建分类
      </el-button>
    </div>

    <el-row :gutter="20">
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>分类列表</span>
              <el-switch v-model="showTree" active-text="树形" inactive-text="列表" />
            </div>
          </template>
          
          <el-table :data="categoryTree" v-loading="loading" stripe :tree-props="{ children: 'children', hasChildren: 'hasChildren' }" row-key="id" default-expand-all>
            <el-table-column prop="name" label="名称" min-width="150">
              <template #default="{ row }">
                <div class="category-item">
                  <el-icon v-if="row.image"><Picture /></el-icon>
                  <span>{{ row.name }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column prop="slug" label="别名" width="150">
              <template #default="{ row }">
                <code class="slug-text">/{{ row.slug }}</code>
              </template>
            </el-table-column>
            <el-table-column prop="sort" label="排序" width="80" />
            <el-table-column label="文章数" width="80">
              <template #default="{ row }">
                <el-tag type="info" size="small">{{ row.posts_count || 0 }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="150" fixed="right">
              <template #default="{ row }">
                <el-button size="small" type="primary" @click="openEditor(row)">编辑</el-button>
                <el-button size="small" type="danger" @click="deleteCategory(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>标签列表</span>
              <el-button size="small" @click="showTagDialog = true">
                <el-icon><Plus /></el-icon>
                新建标签
              </el-button>
            </div>
          </template>
          
          <div class="tag-cloud">
            <el-tag
              v-for="tag in tags"
              :key="tag.id"
              class="tag-item"
              :type="getTagType(tag.count)"
              closable
              @close="deleteTag(tag)"
              @click="editTag(tag)"
            >
              {{ tag.name }}
              <span class="tag-count">({{ tag.count }})</span>
            </el-tag>
          </div>
          
          <div v-if="tags.length === 0" class="empty-state">
            <el-empty description="暂无标签" />
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="editorVisible" :title="isEdit ? '编辑分类' : '新建分类'" width="500px">
      <el-form :model="categoryForm" :rules="categoryRules" ref="categoryFormRef" label-width="100px">
        <el-form-item label="名称" prop="name">
          <el-input v-model="categoryForm.name" placeholder="分类名称" />
        </el-form-item>
        <el-form-item label="别名">
          <el-input v-model="categoryForm.slug" placeholder="URL别名">
            <template #prepend>/</template>
          </el-input>
        </el-form-item>
        <el-form-item label="上级分类">
          <el-select v-model="categoryForm.parent_id" placeholder="选择上级分类" clearable style="width: 100%">
            <el-option label="无（顶级分类）" :value="null" />
            <el-option v-for="cat in flatCategories" :key="cat.id" :label="cat.name" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="categoryForm.description" type="textarea" :rows="3" placeholder="分类描述" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="categoryForm.sort" :min="0" :max="999" />
        </el-form-item>
        <el-form-item label="图标图片">
          <el-input v-model="categoryForm.image" placeholder="图片URL">
            <template #append>
              <el-button @click="showImagePicker">选择</el-button>
            </template>
          </el-input>
        </el-form-item>
        <el-divider>SEO 设置</el-divider>
        <el-form-item label="SEO标题">
          <el-input v-model="categoryForm.meta_title" placeholder="SEO标题" />
        </el-form-item>
        <el-form-item label="SEO描述">
          <el-input v-model="categoryForm.meta_description" type="textarea" :rows="2" placeholder="SEO描述" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editorVisible = false">取消</el-button>
        <el-button type="primary" @click="saveCategory" :loading="saving">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showTagDialog" :title="isEditingTag ? '编辑标签' : '新建标签'" width="400px">
      <el-form :model="tagForm" label-width="80px">
        <el-form-item label="名称">
          <el-input v-model="tagForm.name" placeholder="标签名称" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showTagDialog = false">取消</el-button>
        <el-button type="primary" @click="saveTag" :loading="savingTag">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Picture } from '@element-plus/icons-vue'
import { categoryService, tagService, type Category, type Tag } from '../api/cms'
import { handleApiError, isCancelError } from '../utils/apiErrorHandler'

const loading = ref(false)
const saving = ref(false)
const savingTag = ref(false)
const editorVisible = ref(false)
const showTagDialog = ref(false)
const showTree = ref(true)
const isEdit = ref(false)
const isEditingTag = ref(false)

const categories = ref<Category[]>([])
const tags = ref<Tag[]>([])
const categoryFormRef = ref<FormInstance>()

const categoryForm = reactive({
  id: 0,
  name: '',
  slug: '',
  description: '',
  parent_id: null as number | null,
  sort: 0,
  image: '',
  meta_title: '',
  meta_description: ''
})

const tagForm = reactive({
  id: 0,
  name: ''
})

const categoryRules: FormRules = {
  name: [{ required: true, message: '请输入分类名称', trigger: 'blur' }]
}

const flatCategories = computed(() => {
  const result: Category[] = []
  const flatten = (cats: Category[], prefix = '') => {
    cats.forEach(cat => {
      result.push({ ...cat, name: prefix + cat.name })
      if (cat.children?.length) {
        flatten(cat.children, prefix + '— ')
      }
    })
  }
  flatten(categories.value)
  return result
})

const categoryTree = computed(() => {
  if (showTree.value) {
    return categories.value
  }
  return flatCategories.value
})

onMounted(() => {
  loadCategories()
  loadTags()
})

const loadCategories = async () => {
  loading.value = true
  try {
    const res: any = await categoryService.list({ tree: true })
    categories.value = res.data || []
  } catch (error) {
    handleApiError(error, '加载分类失败')
    categories.value = generateMockCategories()
  } finally {
    loading.value = false
  }
}

const loadTags = async () => {
  try {
    const res: any = await tagService.list()
    tags.value = res.data || []
  } catch (error) {
    handleApiError(error, '加载标签失败')
    tags.value = generateMockTags()
  }
}

const openEditor = (category?: Category) => {
  if (category) {
    isEdit.value = true
    Object.assign(categoryForm, {
      id: category.id,
      name: category.name,
      slug: category.slug,
      description: category.description || '',
      parent_id: category.parent_id,
      sort: category.sort || 0,
      image: category.image || '',
      meta_title: category.meta_title || '',
      meta_description: category.meta_description || ''
    })
  } else {
    isEdit.value = false
    Object.assign(categoryForm, {
      id: 0,
      name: '',
      slug: '',
      description: '',
      parent_id: null,
      sort: 0,
      image: '',
      meta_title: '',
      meta_description: ''
    })
  }
  editorVisible.value = true
}

const saveCategory = async () => {
  if (!categoryFormRef.value) return
  await categoryFormRef.value.validate(async (valid) => {
    if (!valid) return
    saving.value = true
    try {
      const data = { ...categoryForm }
      if (isEdit.value) {
        await categoryService.update(categoryForm.id, data)
        ElMessage.success('分类更新成功')
      } else {
        await categoryService.create(data)
        ElMessage.success('分类创建成功')
      }
      editorVisible.value = false
      loadCategories()
    } catch (error) {
      handleApiError(error, '保存失败')
      loadCategories()
    } finally {
      saving.value = false
    }
  })
}

const deleteCategory = async (category: Category) => {
  try {
    await ElMessageBox.confirm('确定要删除该分类吗？', '确认删除', { type: 'warning' })
    await categoryService.delete(category.id)
    ElMessage.success('分类已删除')
    loadCategories()
  } catch (error: any) {
    if (isCancelError(error)) return
    handleApiError(error, '删除失败')
  }
}

const showImagePicker = () => {
  ElMessage.info('图片选择器功能开发中')
}

const editTag = (tag: Tag) => {
  isEditingTag.value = true
  tagForm.id = tag.id
  tagForm.name = tag.name
  showTagDialog.value = true
}

const saveTag = async () => {
  if (!tagForm.name.trim()) {
    ElMessage.error('请输入标签名称')
    return
  }
  savingTag.value = true
  try {
    if (isEditingTag.value) {
      await tagService.update(tagForm.id, { name: tagForm.name })
      ElMessage.success('标签更新成功')
    } else {
      await tagService.create({ name: tagForm.name })
      ElMessage.success('标签创建成功')
    }
    showTagDialog.value = false
    tagForm.name = ''
    tagForm.id = 0
    isEditingTag.value = false
    loadTags()
  } catch (error) {
    handleApiError(error, '保存失败')
    loadTags()
  } finally {
    savingTag.value = false
  }
}

const deleteTag = async (tag: Tag) => {
  try {
    await ElMessageBox.confirm(`确定要删除标签"${tag.name}"吗？`, '确认删除', { type: 'warning' })
    await tagService.delete(tag.id)
    ElMessage.success('标签已删除')
    loadTags()
  } catch (error: any) {
    if (isCancelError(error)) return
    handleApiError(error, '删除失败')
  }
}

const getTagType = (count: number) => {
  if (count > 20) return 'danger'
  if (count > 10) return 'warning'
  return ''
}

const generateMockCategories = (): Category[] => [
  {
    id: 1,
    name: '前端开发',
    slug: 'frontend',
    description: '前端技术相关文章',
    parent_id: null,
    sort: 1,
    image: '',
    created_at: '',
    updated_at: '',
    posts_count: 15,
    children: [
      { id: 2, name: 'Vue', slug: 'vue', description: '', parent_id: 1, sort: 1, image: '', created_at: '', updated_at: '', posts_count: 8 },
      { id: 3, name: 'React', slug: 'react', description: '', parent_id: 1, sort: 2, image: '', created_at: '', updated_at: '', posts_count: 5 }
    ]
  },
  {
    id: 4,
    name: '后端开发',
    slug: 'backend',
    description: '后端技术相关文章',
    parent_id: null,
    sort: 2,
    image: '',
    created_at: '',
    updated_at: '',
    posts_count: 12,
    children: [
      { id: 5, name: 'Go', slug: 'go', description: '', parent_id: 4, sort: 1, image: '', created_at: '', updated_at: '', posts_count: 7 },
      { id: 6, name: 'Python', slug: 'python', description: '', parent_id: 4, sort: 2, image: '', created_at: '', updated_at: '', posts_count: 5 }
    ]
  },
  {
    id: 7,
    name: 'DevOps',
    slug: 'devops',
    description: '运维与部署相关文章',
    parent_id: null,
    sort: 3,
    image: '',
    created_at: '',
    updated_at: '',
    posts_count: 8
  }
]

const generateMockTags = (): Tag[] => [
  { id: 1, name: 'Vue', slug: 'vue', count: 15, created_at: '' },
  { id: 2, name: 'React', slug: 'react', count: 12, created_at: '' },
  { id: 3, name: 'Go', slug: 'go', count: 18, created_at: '' },
  { id: 4, name: 'Python', slug: 'python', count: 10, created_at: '' },
  { id: 5, name: 'Docker', slug: 'docker', count: 8, created_at: '' },
  { id: 6, name: 'Kubernetes', slug: 'kubernetes', count: 5, created_at: '' },
  { id: 7, name: 'TypeScript', slug: 'typescript', count: 22, created_at: '' },
  { id: 8, name: 'JavaScript', slug: 'javascript', count: 25, created_at: '' }
]
</script>

<style scoped>
.categories-management {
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

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.category-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.slug-text {
  font-size: 0.75rem;
  padding: 2px 6px;
  background: var(--el-fill-color-light);
  border-radius: 4px;
  color: var(--el-text-color-secondary);
}

.tag-cloud {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.tag-item {
  cursor: pointer;
  padding: 6px 12px;
}

.tag-count {
  margin-left: 4px;
  font-size: 0.75rem;
  opacity: 0.7;
}

.empty-state {
  padding: 40px 0;
}
</style>
