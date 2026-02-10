/**
 * 翻译服务
 * 提供多种翻译方式的集成
 */

export interface TranslationConfig {
  provider: 'libre' | 'google' | 'deepl' | 'openai'
  apiKey?: string
  apiUrl?: string
}

export interface TranslationResult {
  originalText: string
  translatedText: string
  sourceLang: string
  targetLang: string
}

/**
 * LibreTranslate 翻译（免费开源）
 */
export class LibreTranslateProvider {
  private apiUrl: string

  constructor(apiUrl?: string) {
    this.apiUrl = apiUrl || 'https://libretranslate.de/translate'; // Use the default URL if apiUrl is not provided
  }

  async translate(text: string, targetLang: string, sourceLang: string = 'auto'): Promise<string> {
    try {
      const response = await fetch(this.apiUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          q: text,
          source: sourceLang,
          target: targetLang,
          format: 'text',
        }),
      })

      if (!response.ok) {
        throw new Error(`Translation failed: ${response.statusText}`)
      }

      const data = await response.json()
      return data.translatedText
    } catch (error) {
      console.error('LibreTranslate error:', error)
      throw error
    }
  }
}

/**
 * Google Translate API（需要 API Key）
 */
export class GoogleTranslateProvider {
  private apiKey: string
  private apiUrl: string = 'https://translation.googleapis.com/language/translate/v2'

  constructor(apiKey: string) {
    this.apiKey = apiKey
  }

  async translate(text: string, targetLang: string, sourceLang: string = 'auto'): Promise<string> {
    try {
      const response = await fetch(`${this.apiUrl}?key=${this.apiKey}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          q: text,
          source: sourceLang === 'auto' ? undefined : sourceLang,
          target: targetLang,
          format: 'text',
        }),
      })

      if (!response.ok) {
        throw new Error(`Translation failed: ${response.statusText}`)
      }

      const data = await response.json()
      return data.data.translations[0].translatedText
    } catch (error) {
      console.error('Google Translate error:', error)
      throw error
    }
  }
}

/**
 * DeepL API（需要 API Key，高质量翻译）
 */
export class DeepLProvider {
  private apiKey: string
  private apiUrl: string = 'https://api-free.deepl.com/v2/translate'

  constructor(apiKey: string) {
    this.apiKey = apiKey
  }

  async translate(text: string, targetLang: string, sourceLang: string = 'auto'): Promise<string> {
    try {
      const response = await fetch(this.apiUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `DeepL-Auth-Key ${this.apiKey}`,
        },
        body: JSON.stringify({
          text: [text],
          source_lang: sourceLang === 'auto' ? undefined : sourceLang.toUpperCase(),
          target_lang: targetLang.toUpperCase(),
        }),
      })

      if (!response.ok) {
        throw new Error(`Translation failed: ${response.statusText}`)
      }

      const data = await response.json()
      return data.translations[0].text
    } catch (error) {
      console.error('DeepL error:', error)
      throw error
    }
  }
}

/**
 * OpenAI API（支持 GPT-3.5/GPT-4）
 */
export class OpenAIProvider {
  private apiKey: string
  private apiUrl: string = 'https://api.openai.com/v1/chat/completions'

  constructor(apiKey: string) {
    this.apiKey = apiKey
  }

  async translate(text: string, targetLang: string, sourceLang: string = 'auto'): Promise<string> {
    try {
      const langNames: Record<string, string> = {
        'zh': 'Chinese',
        'en': 'English',
        'ja': 'Japanese',
        'ko': 'Korean',
        'fr': 'French',
        'de': 'German',
        'es': 'Spanish',
      }

      const response = await fetch(this.apiUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${this.apiKey}`,
        },
        body: JSON.stringify({
          model: 'gpt-3.5-turbo',
          messages: [
            {
              role: 'system',
              content: `You are a professional translator. Translate the following text to ${langNames[targetLang] || targetLang}.${sourceLang !== 'auto' ? ` The source language is ${langNames[sourceLang] || sourceLang}.` : ''} Return only the translated text without any explanation.`
            },
            {
              role: 'user',
              content: text
            }
          ],
          temperature: 0.3,
        }),
      })

      if (!response.ok) {
        throw new Error(`Translation failed: ${response.statusText}`)
      }

      const data = await response.json()
      return data.choices[0].message.content.trim()
    } catch (error) {
      console.error('OpenAI error:', error)
      throw error
    }
  }
}

/**
 * 翻译服务管理器
 */
export class TranslationService {
  private provider: LibreTranslateProvider | GoogleTranslateProvider | DeepLProvider | OpenAIProvider

  constructor(config: TranslationConfig) {
    switch (config.provider) {
      case 'libre':
        this.provider = new LibreTranslateProvider(config.apiUrl)
        break
      case 'google':
        if (!config.apiKey) throw new Error('Google Translate requires API key')
        this.provider = new GoogleTranslateProvider(config.apiKey)
        break
      case 'deepl':
        if (!config.apiKey) throw new Error('DeepL requires API key')
        this.provider = new DeepLProvider(config.apiKey)
        break
      case 'openai':
        if (!config.apiKey) throw new Error('OpenAI requires API key')
        this.provider = new OpenAIProvider(config.apiKey)
        break
      default:
        this.provider = new LibreTranslateProvider()
    }
  }

  async translate(text: string, targetLang: string, sourceLang: string = 'auto'): Promise<string> {
    return await this.provider.translate(text, targetLang, sourceLang)
  }

  /**
   * 批量翻译
   */
  async translateBatch(texts: string[], targetLang: string, sourceLang: string = 'auto'): Promise<string[]> {
    const results = await Promise.allSettled(
      texts.map(text => this.translate(text, targetLang, sourceLang))
    )

    return results.map((result, index) => {
      if (result.status === 'fulfilled') {
        return result.value
      } else {
        console.error(`Failed to translate text at index ${index}:`, result.reason)
        return texts[index] || '' // 返回原文本或空字符串
      }
    }).filter((item): item is string => typeof item === 'string')
  }
}

/**
 * 创建翻译服务实例
 */
export function createTranslationService(config: TranslationConfig): TranslationService {
  return new TranslationService(config)
}

/**
 * 默认配置（使用免费的 LibreTranslate）
 */
export const defaultTranslationConfig: TranslationConfig = {
  provider: 'libre',
  apiUrl: 'https://libretranslate.de/translate', // 公共实例
}

/**
 * 创建默认翻译服务
 */
export const defaultTranslationService = createTranslationService(defaultTranslationConfig)