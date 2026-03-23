<template>
  <div class="menus-management">
    <div class="page-header">
      <div>
        <h2>菜单管理</h2>
        <p class="page-subtitle">管理网站导航菜单，支持多位置多层级</p>
      </div>
      <el-button type="primary" @click="openEditor()">
        <el-icon><Plus /></el-icon>
        添加菜单项
      </el-button>
    </div>

    <el-row :gutter="20">
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>菜单结构</span>
              <el-select v-model="currentPosition" placeholder="选择菜单位置" style="width: 200px">
                <el-option label="顶部导航" value="header" />
                <el-option label="底部导航" value="footer" />
                <el-option label="侧边栏" value="sidebar" />
                <el-option label="移动端" value="mobile" />
              </el-select>
            </div>
          </template>

          <div class="menu-builder">
            <div class="menu-list" v-loading="loading">
              <div v-if="menuItems.length === 0" class="empty-menu">
                <el-empty description="暂无菜单项，点击添加按钮创建">
                  <el-button type="primary" @click="openEditor()">添加菜单项</el-button>
                </el-empty>
              </div>

              <el-table
                v-else
                :data="menuItems"
                row-key="id"
                :tree-props="{ children: 'children', hasChildren: 'hasChildren' }"
                default-expand-all
                style="width: 100%"
              >
                <el-table-column label="菜单项" min-width="200">
                  <template #default="{ row }">
                    <div class="menu-item">
                      <el-icon class="menu-icon"><component :is="row.icon || 'Menu'" /></el-icon>
                      <span class="menu-name">{{ row.name }}</span>
                      <el-tag v-if="row.css_class" size="small" type="info">{{ row.css_class }}</el-tag>
                    </div>
                  </template>
                </el-table-column>
                <el-table-column prop="url" label="链接" min-width="150">
                  <template #default="{ row }">
                    <code class="url-text">{{ row.url || '/' }}</code>
                  </template>
                </el-table-column>
                <el-table-column label="打开方式" width="100">
                  <template #default="{ row }">
                    <el-tag size="small">{{ row.target === '_blank' ? '新窗口' : '当前页' }}</el-tag>
                  </template>
                </el-table-column>
                <el-table-column prop="sort" label="排序" width="80" />
                <el-table-column label="状态" width="80">
                  <template #default="{ row }">
                    <el-switch
                      v-model="row.is_active"
                      @change="toggleActive(row)"
                    />
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="150" fixed="right">
                  <template #default="{ row }">
                    <el-button size="small" type="primary" @click="openEditor(row)">编辑</el-button>
                    <el-button size="small" type="danger" @click="deleteMenu(row)">删除</el-button>
                  </template>
                </el-table-column>
              </el-table>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="8">
        <el-card>
          <template #header>
            <span>快速添加</span>
          </template>
          <div class="quick-add">
            <div class="quick-item" @click="quickAdd({ name: '首页', url: '/', icon: 'HomeFilled', position: 'header' })">
              <el-icon><HomeFilled /></el-icon>
              <span>首页</span>
            </div>
            <div class="quick-item" @click="quickAdd({ name: '博客', url: '/blog', icon: 'Document', position: 'header' })">
              <el-icon><Document /></el-icon>
              <span>博客</span>
            </div>
            <div class="quick-item" @click="quickAdd({ name: '关于我们', url: '/about', icon: 'User', position: 'header' })">
              <el-icon><User /></el-icon>
              <span>关于我们</span>
            </div>
            <div class="quick-item" @click="quickAdd({ name: '联系页面', url: '/contact', icon: 'Message', position: 'header' })">
              <el-icon><Message /></el-icon>
              <span>联系页面</span>
            </div>
            <div class="quick-item" @click="quickAdd({ name: '隐私政策', url: '/privacy', icon: 'Lock', position: 'footer' })">
              <el-icon><Lock /></el-icon>
              <span>隐私政策</span>
            </div>
            <div class="quick-item" @click="quickAdd({ name: '服务条款', url: '/terms', icon: 'DocumentCopy', position: 'footer' })">
              <el-icon><DocumentCopy /></el-icon>
              <span>服务条款</span>
            </div>
          </div>
        </el-card>

        <el-card style="margin-top: 16px;">
          <template #header>
            <span>菜单位置说明</span>
          </template>
          <el-descriptions :column="1" border size="small">
            <el-descriptions-item label="顶部导航 (header)">
              网站顶部主导航栏，通常放置主要页面链接
            </el-descriptions-item>
            <el-descriptions-item label="底部导航 (footer)">
              网站底部导航，通常放置法律声明、联系方式等
            </el-descriptions-item>
            <el-descriptions-item label="侧边栏 (sidebar)">
              页面侧边栏导航，可放置分类、标签等
            </el-descriptions-item>
            <el-descriptions-item label="移动端 (mobile)">
              移动端响应式导航菜单
            </el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="editorVisible" :title="isEdit ? '编辑菜单项' : '添加菜单项'" width="500px">
      <el-form :model="menuForm" :rules="menuRules" ref="menuFormRef" label-width="100px">
        <el-form-item label="菜单名称" prop="name">
          <el-input v-model="menuForm.name" placeholder="菜单显示名称" />
        </el-form-item>
        <el-form-item label="标题">
          <el-input v-model="menuForm.title" placeholder="鼠标悬停显示的提示" />
        </el-form-item>
        <el-form-item label="链接地址" prop="url">
          <el-input v-model="menuForm.url" placeholder="/about">
            <template #prepend>/</template>
          </el-input>
        </el-form-item>
        <el-form-item label="菜单位置" prop="position">
          <el-select v-model="menuForm.position" placeholder="选择菜单位置" style="width: 100%">
            <el-option label="顶部导航" value="header" />
            <el-option label="底部导航" value="footer" />
            <el-option label="侧边栏" value="sidebar" />
            <el-option label="移动端" value="mobile" />
          </el-select>
        </el-form-item>
        <el-form-item label="上级菜单">
          <el-select v-model="menuForm.parent_id" placeholder="选择上级菜单（可选）" clearable style="width: 100%">
            <el-option label="无（顶级菜单）" :value="0" />
            <el-option v-for="item in parentMenus" :key="item.id" :label="item.name" :value="item.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="menuForm.icon" placeholder="Element Plus 图标名称">
            <template #append>
              <el-button @click="showIconPicker">选择</el-button>
            </template>
          </el-input>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="menuForm.sort" :min="0" :max="999" />
        </el-form-item>
        <el-form-item label="打开方式">
          <el-radio-group v-model="menuForm.target">
            <el-radio label="_self">当前窗口</el-radio>
            <el-radio label="_blank">新窗口</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="CSS类名">
          <el-input v-model="menuForm.css_class" placeholder="自定义CSS类名（可选）" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="menuForm.description" type="textarea" :rows="2" placeholder="菜单描述" />
        </el-form-item>
        <el-form-item label="启用状态">
          <el-switch v-model="menuForm.is_active" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editorVisible = false">取消</el-button>
        <el-button type="primary" @click="saveMenu" :loading="saving">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
  Plus, Menu, HomeFilled, Document, User, Message, Lock,
  DocumentCopy
} from '@element-plus/icons-vue'
import { menuService, type Menu as MenuType } from '../api/cms'
import { handleApiError, isCancelError } from '../utils/apiErrorHandler'

const loading = ref(false)
const saving = ref(false)
const editorVisible = ref(false)
const isEdit = ref(false)
const currentPosition = ref('header')
const menuItems = ref<MenuType[]>([])
const menuFormRef = ref<FormInstance>()

const menuForm = reactive({
  id: 0,
  name: '',
  title: '',
  url: '',
  icon: '',
  target: '_self',
  position: 'header',
  parent_id: 0,
  sort: 0,
  is_active: true,
  css_class: '',
  description: ''
})

const menuRules: FormRules = {
  name: [{ required: true, message: '请输入菜单名称', trigger: 'blur' }],
  url: [{ required: true, message: '请输入链接地址', trigger: 'blur' }],
  position: [{ required: true, message: '请选择菜单位置', trigger: 'change' }]
}

const parentMenus = computed(() => {
  const flatten = (menus: MenuType[], result: MenuType[] = []): MenuType[] => {
    menus.forEach(menu => {
      result.push(menu)
      if (menu.children?.length) {
        flatten(menu.children, result)
      }
    })
    return result
  }
  return flatten(menuItems.value).filter(m => m.id !== menuForm.id)
})

onMounted(() => {
  loadMenus()
})

const loadMenus = async () => {
  loading.value = true
  try {
    const res: any = await menuService.list({ position: currentPosition.value })
    menuItems.value = res.data || []
  } catch (error) {
    handleApiError(error, '加载菜单失败')
    menuItems.value = generateMockMenus()
  } finally {
    loading.value = false
  }
}

const openEditor = (menu?: MenuType) => {
  if (menu) {
    isEdit.value = true
    Object.assign(menuForm, {
      id: menu.id,
      name: menu.name,
      title: menu.title || '',
      url: menu.url || '',
      icon: menu.icon || '',
      target: menu.target || '_self',
      position: menu.position,
      parent_id: menu.parent_id || 0,
      sort: menu.sort || 0,
      is_active: menu.is_active ?? true,
      css_class: menu.css_class || '',
      description: menu.description || ''
    })
  } else {
    isEdit.value = false
    Object.assign(menuForm, {
      id: 0,
      name: '',
      title: '',
      url: '',
      icon: '',
      target: '_self',
      position: currentPosition.value,
      parent_id: 0,
      sort: menuItems.value.length,
      is_active: true,
      css_class: '',
      description: ''
    })
  }
  editorVisible.value = true
}

const saveMenu = async () => {
  if (!menuFormRef.value) return
  await menuFormRef.value.validate(async (valid) => {
    if (!valid) return
    saving.value = true
    try {
      const data = { ...menuForm }
      if (isEdit.value) {
        await menuService.update(menuForm.id, data)
        ElMessage.success('菜单更新成功')
      } else {
        await menuService.create(data)
        ElMessage.success('菜单创建成功')
      }
      editorVisible.value = false
      loadMenus()
    } catch (error) {
      handleApiError(error, '保存失败')
      loadMenus()
    } finally {
      saving.value = false
    }
  })
}

const deleteMenu = async (menu: MenuType) => {
  try {
    await ElMessageBox.confirm('确定要删除该菜单项吗？', '确认删除', { type: 'warning' })
    await menuService.delete(menu.id)
    ElMessage.success('菜单已删除')
    loadMenus()
  } catch (error: any) {
    if (isCancelError(error)) return
    handleApiError(error, '删除失败')
  }
}

const toggleActive = async (menu: MenuType) => {
  try {
    await menuService.update(menu.id, { is_active: menu.is_active })
    ElMessage.success('状态已更新')
  } catch (error) {
    handleApiError(error, '状态更新失败')
  }
}

const quickAdd = async (data: Partial<MenuType>) => {
  try {
    await menuService.create({
      name: data.name || '',
      url: data.url || '/',
      icon: data.icon || '',
      position: data.position || 'header',
      sort: menuItems.value.length,
      is_active: true
    })
    ElMessage.success('菜单添加成功')
    loadMenus()
  } catch (error) {
    handleApiError(error, '添加失败')
    loadMenus()
  }
}

const showIconPicker = () => {
  ElMessage.info('图标选择器功能开发中，可手动输入 Element Plus 图标名称')
}

const generateMockMenus = (): MenuType[] => [
  { id: 1, name: '首页', title: '返回首页', url: '/', icon: 'HomeFilled', target: '_self', position: 'header', parent_id: 0, sort: 1, is_active: true, css_class: '', description: '' },
  { id: 2, name: '博客', title: '浏览博客文章', url: '/blog', icon: 'Document', target: '_self', position: 'header', parent_id: 0, sort: 2, is_active: true, css_class: '', description: '' },
  { id: 3, name: '文档', title: '开发文档', url: '/docs', icon: 'Memo', target: '_self', position: 'header', parent_id: 0, sort: 3, is_active: true, css_class: '', description: '' },
  { id: 4, name: '关于', title: '关于我们', url: '/about', icon: 'User', target: '_self', position: 'header', parent_id: 0, sort: 4, is_active: true, css_class: '', description: '' }
]
</script>

<style scoped>
.menus-management {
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

.menu-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.menu-icon {
  color: var(--el-text-color-secondary);
}

.menu-name {
  font-weight: 500;
}

.url-text {
  font-size: 0.75rem;
  padding: 2px 6px;
  background: var(--el-fill-color-light);
  border-radius: 4px;
  color: var(--el-text-color-secondary);
}

.empty-menu {
  padding: 40px 0;
}

.quick-add {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 10px;
}

.quick-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px;
  background: var(--el-fill-color-light);
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.quick-item:hover {
  background: var(--el-fill-color);
  transform: translateX(4px);
}

.quick-item span {
  font-size: 0.9rem;
}
</style>
