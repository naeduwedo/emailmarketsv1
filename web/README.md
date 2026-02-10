# AideCMS 官方网站

基于 Vite + Vue 3 + TypeScript 构建的 AideCMS 项目官方宣传网站。

## ✨ 特性

- 🚀 Vite - 极速的开发体验
- ⚡️ Vue 3 + TypeScript - 现代化的前端技术栈  
- 🎨 响应式设计 - 完美适配各种设备
- 🌈 现代 UI - 渐变色、动画、毛玻璃效果
- 📱 移动端优化 - 触控友好的交互体验

## 🚀 快速开始

```bash
# 安装依赖
npm install

# 开发模式
npm run dev

# 构建
npm run build
```

## 🌍 环境配置

如需自定义环境变量，请复制 `.env.example` 文件为 `.env` 并修改相应配置：

```bash
# 复制示例配置文件
cp .env.example .env

# 编辑配置文件
nano .env  # 或使用你喜欢的编辑器
```

## 📝 环境变量说明

| 变量名 | 默认值 | 描述 |
|--------|--------|------|
| VITE_API_BASE_URL | http://localhost:8888/api | 后端API地址 |
| VITE_APP_TITLE | AideCMS Web | 应用标题 |
| VITE_I18N_LOCALE | en | 默认语言 |
| VITE_FEATURE_TRANSLATION_ENABLED | true | 是否启用翻译功能 |

访问 http://localhost:5173

## 📝 License

MIT
