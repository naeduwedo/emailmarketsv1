# 多语言支持

前端项目现在支持中英文双语切换。

## 功能特性

- ✅ 中英文双语支持
- ✅ 语言切换按钮在导航栏
- ✅ 语言选择保存在 localStorage，刷新后保持
- ✅ 扩展性设计，可通过 admin 后台添加更多语言

## 使用方法

### 用户侧

1. 点击导航栏右上角的语言切换按钮（中文/EN）
2. 页面内容会自动切换到对应语言
3. 语言选择会自动保存

### 开发者侧

#### 添加新的翻译文本

在 `src/locales/zh.ts` 和 `src/locales/en.ts` 中添加对应的翻译：

```typescript
// zh.ts
export default {
  your: {
    section: {
      title: '标题',
      desc: '描述'
    }
  }
}
```

```typescript
// en.ts
export default {
  your: {
    section: {
      title: 'Title',
      desc: 'Description'
    }
  }
}
```

#### 在组件中使用

```vue
<template>
  <h1>{{ $t('your.section.title') }}</h1>
  <p>{{ $t('your.section.desc') }}</p>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t, locale } = useI18n()

// 或者在代码中使用
const title = t('your.section.title')

// 切换语言
const switchLanguage = () => {
  locale.value = 'en' // 或 'zh'
}
</script>
```

#### 使用 Store 切换语言

```typescript
import { useLocaleStore } from '@/stores/locale'

const localeStore = useLocaleStore()

// 切换语言
localeStore.setLocale('en')

// 或在中英文之间切换
localeStore.toggleLocale()
```

## 已支持的组件

以下组件已完整支持多语言：

- ✅ NavBar (导航栏)
- ✅ Footer (页脚)
- ✅ Home (首页)
- ✅ Login (登录页)
- ✅ Register (注册页)

待更新的组件：

- ⏳ Features (功能页)
- ⏳ Docs (文档页)
- ⏳ Profile (个人资料页)
- ⏳ CustomerServiceDemo (客服演示)

## 添加新语言

要在前端添加新语言（如日语、法语等）：

1. 创建 `src/locales/ja.ts` (或对应语言代码)

```typescript
export default {
  nav: {
    home: 'ホーム',
    // ... 其他翻译
  }
  // ...
}
```

2. 在 `src/locales/index.ts` 中导入并注册：

```typescript
import ja from './ja'

const messages = {
  zh,
  en,
  ja  // 添加新语言
}
```

3. 在导航栏中添加语言选择器（可选）

## 技术栈

- [vue-i18n](https://vue-i18n.intlify.dev/) - Vue 3 的国际化插件
- [Pinia](https://pinia.vuejs.org/) - 状态管理

## 注意事项

1. 翻译键名使用点号分隔，例如：`'home.hero.title'`
2. 建议保持键名在中英文翻译文件中一致
3. 复数形式、日期格式等需要额外配置时，请参考 vue-i18n 官方文档
4. 如果需要在后台动态管理语言，可以通过 API 从 admin 获取翻译并合并到 messages
