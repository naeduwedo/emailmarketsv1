# 页面自动翻译功能

## 功能概述

这是一个基于 Vue 3 的页面自动翻译功能，可以将当前页面的所有文本实时翻译成选择的语言。

## 主要特性

- ✅ **实时翻译**: 点击按钮即可翻译当前页面的所有文本
- ✅ **多种翻译提供商**: 支持 LibreTranslate、Google Translate、DeepL、OpenAI
- ✅ **智能文本提取**: 自动识别和提取页面中需要翻译的文本
- ✅ **翻译进度显示**: 实时显示翻译进度百分比
- ✅ **智能过滤**: 自动跳过代码、已翻译文本、特殊字符等
- ✅ **一键恢复**: 刷新页面即可恢复原始文本

## 快速开始

### 1. 默认配置（无需 API Key）

系统默认使用 **LibreTranslate** 公共实例，无需配置任何 API Key 即可使用:

```typescript
// 配置位置: web/src/config/translation.ts
provider: 'libre',  // 默认使用 LibreTranslate
```

### 2. 使用翻译功能

在导航栏中点击 **"🌐 页面翻译"** 按钮即可开始翻译:

1. 选择目标语言（通过语言切换按钮选择中文/英文）
2. 点击 "🌐 页面翻译" 按钮
3. 等待翻译完成（会显示进度百分比）
4. 翻译完成后，页面内容将自动切换为目标语言
5. 再次点击按钮或刷新页面可恢复原始文本

## 配置翻译提供商

### LibreTranslate（免费，推荐用于测试）

```typescript
export const translationConfig = {
  provider: 'libre',
  apiUrl: 'https://libretranslate.de/translate',
  apiKey: '',
}
```

**优点**:
- 完全免费
- 无需 API Key
- 开源

**缺点**:
- 公共实例可能不稳定
- 翻译质量一般

---

### Google Translate（高质量）

1. 前往 [Google Cloud Console](https://cloud.google.com/translate)
2. 创建项目并启用 Cloud Translation API
3. 创建 API Key
4. 配置翻译服务:

```typescript
export const translationConfig = {
  provider: 'google',
  apiKey: 'your-google-api-key-here',
}
```

**优点**:
- 翻译质量高
- 支持多种语言
- 稳定可靠

**缺点**:
- 需要 API Key
- 按使用量收费

---

### DeepL（最高质量）

1. 前往 [DeepL API](https://www.deepl.com/pro-api)
2. 注册账号并创建 API Key
3. 配置翻译服务:

```typescript
export const translationConfig = {
  provider: 'deepl',
  apiKey: 'your-deepl-api-key-here',
}
```

**优点**:
- 翻译质量最高
- 支持更多语言特性

**缺点**:
- 需要 API Key
- 按字符数收费

---

### OpenAI GPT（最灵活）

1. 前往 [OpenAI Platform](https://platform.openai.com/api-keys)
2. 创建 API Key
3. 配置翻译服务:

```typescript
export const translationConfig = {
  provider: 'openai',
  apiKey: 'your-openai-api-key-here',
}
```

**优点**:
- 最灵活，支持自定义翻译风格
- 可使用 GPT-4 等高级模型

**缺点**:
- 需要 API Key
- 翻译速度较慢
- 成本较高

## 高级配置

### 自定义过滤规则

在 `web/src/config/translation.ts` 中可以配置跳过翻译的元素:

```typescript
autoTranslate: {
  skipSelectors: [
    'script',
    'style',
    'code',
    'pre',
    '.no-translate',      // 跳过带有此 class 的元素
    '[data-no-translate]', // 跳过有此属性的元素
  ],
  minLength: 2,    // 跳过少于 2 个字符的文本
  maxLength: 500, // 跳过超过 500 个字符的文本
}
```

### 批量翻译设置

```typescript
settings: {
  batchSize: 10,         // 每次翻译的文本数量
  requestDelay: 100,     // 请求间隔（毫秒）
  maxRetries: 3,         // 最大重试次数
  timeout: 10000,        // 超时时间（毫秒）
}
```

## 使用示例

### 在组件中使用

```vue
<script setup lang="ts">
import { useAutoTranslate } from '@/composables/useAutoTranslate'

const {
  isTranslating,
  progress,
  translatePage,
  restoreOriginal,
} = useAutoTranslate()

// 翻译页面到英文
const handleTranslate = async () => {
  await translatePage('en')
}

// 恢复原始文本
const handleRestore = () => {
  restoreOriginal()
}
</script>
```

### 程序化调用

```typescript
import { createTranslationService } from '@/services/translationService'
import { getTranslationConfig } from '@/config/translation'

const service = createTranslationService(getTranslationConfig())

// 翻译单个文本
const translated = await service.translate('你好', 'en')
console.log(translated) // "Hello"

// 批量翻译
const texts = ['你好', '世界', '欢迎']
const results = await service.translateBatch(texts, 'en')
console.log(results) // ["Hello", "World", "Welcome"]
```

## 注意事项

1. **性能考虑**
   - 翻译大型页面可能需要较长时间
   - 建议设置合理的 `maxLength` 限制
   - 公共翻译服务可能有速率限制

2. **翻译质量**
   - 不同提供商的翻译质量差异较大
   - DeepL 和 OpenAI 提供最高质量的翻译
   - 技术文档建议使用专业翻译服务

3. **成本控制**
   - Google、DeepL、OpenAI 按使用量收费
   - 建议监控 API 使用量
   - 可以设置每日翻译限制

4. **稳定性**
   - 公共实例可能不稳定
   - 生产环境建议使用付费服务或自建实例

## 故障排除

### 翻译失败

**问题**: 点击翻译按钮没有反应或报错

**解决方案**:
1. 检查网络连接
2. 检查 API Key 是否正确
3. 检查 API 配额是否用完
4. 查看浏览器控制台错误信息

### 翻译质量差

**问题**: 翻译结果不准确

**解决方案**:
1. 更换翻译提供商（推荐 DeepL 或 OpenAI）
2. 检查源语言检测是否正确
3. 对于技术文档，考虑使用人工翻译

### 请求过于频繁

**问题**: 翻译被限流

**解决方案**:
1. 增加 `requestDelay` 值
2. 减少 `batchSize` 值
3. 使用付费 API 获得更高限额

## 未来改进

- [ ] 支持更多翻译提供商
- [ ] 添加翻译缓存机制
- [ ] 支持自定义翻译词典
- [ ] 添加翻译质量评分
- [ ] 支持实时预览翻译效果
- [ ] 添加翻译历史记录

## 许可证

MIT
