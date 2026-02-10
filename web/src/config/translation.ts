/**
 * 翻译配置
 * 配置翻译服务提供商和 API 密钥
 */

export const translationConfig = {
  /**
   * 翻译服务提供商
   * 可选值: 'libre', 'google', 'deepl', 'openai'
   *
   * - libre: LibreTranslate（免费开源，无需 API Key）
   * - google: Google Translate（需要 API Key）
   * - deepl: DeepL（高质量翻译，需要 API Key）
   * - openai: OpenAI GPT（需要 API Key）
   */
  provider: 'libre' as const,

  /**
   * API 密钥（根据选择的提供商配置）
   *
   * Google Translate API Key: https://cloud.google.com/translate
   * DeepL API Key: https://www.deepl.com/pro-api
   * OpenAI API Key: https://platform.openai.com/api-keys
   */
  apiKey: '',

  /**
   * 自定义 API URL
   *
   * 对于 LibreTranslate，可以使用公共实例或自建实例:
   * - 公共实例: https://libretranslate.de/translate
   * - 公共实例2: https://libretranslate.com/translate
   * - 自建实例: http://your-server:5000/translate
   */
  apiUrl: 'https://libretranslate.de/translate',

  /**
   * 翻译设置
   */
  settings: {
    /**
     * 批量翻译大小
     * 每次请求翻译的文本数量
     */
    batchSize: 10,

    /**
     * 请求间隔（毫秒）
     * 避免请求过快被限流
     */
    requestDelay: 100,

    /**
     * 最大重试次数
     */
    maxRetries: 3,

    /**
     * 超时时间（毫秒）
     */
    timeout: 10000,
  },

  /**
   * 自动翻译设置
   */
  autoTranslate: {
    /**
     * 是否启用自动翻译
     */
    enabled: true,

    /**
     * 默认目标语言
     * 用户未选择时的默认翻译语言
     */
    defaultTargetLang: 'en',

    /**
     * 跳过已翻译的元素
     * 检测并跳过已经通过 i18n 翻译的元素
     */
    skipI18nElements: true,

    /**
     * 跳过的最小文本长度
     * 少于该长度的文本不会被翻译
     */
    minLength: 2,

    /**
     * 跳过的最大文本长度
     * 超过该长度的文本不会被翻译（避免翻译大量内容）
     */
    maxLength: 500,

    /**
     * 跳过的选择器
     * 匹配这些选择器的元素内的文本不会被翻译
     */
    skipSelectors: [
      'script',
      'style',
      'noscript',
      'code',
      'pre',
      '.no-translate',
      '[data-no-translate]',
    ],
  },
}

/**
 * 获取翻译配置
 */
export function getTranslationConfig() {
  return translationConfig
}

/**
 * 更新翻译配置
 */
export function updateTranslationConfig(updates: Partial<typeof translationConfig>) {
  Object.assign(translationConfig, updates)
}
