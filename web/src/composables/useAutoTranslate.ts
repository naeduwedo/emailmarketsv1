import { ref, type Ref } from 'vue'
import { getEnvironmentTranslationService } from '@/services/envAwareTranslationService'

export interface TranslatedText {
  original: string
  translated: string
  element: HTMLElement
}

export function useAutoTranslate() {
  const isTranslating = ref(false)
  const progress = ref(0)
  const translations: Ref<TranslatedText[]> = ref([])

  /**
   * 提取页面中的所有可翻译文本
   */
  const extractTextNodes = (): Array<{ element: HTMLElement; text: string }> => {
    const results: Array<{ element: HTMLElement; text: string }> = []
    const walker = document.createTreeWalker(
      document.body,
      NodeFilter.SHOW_TEXT,
      {
        acceptNode: (node) => {
          const text = node.textContent?.trim()
          if (!text) return NodeFilter.FILTER_REJECT

          // 跳过空文本
          if (text.length === 0) return NodeFilter.FILTER_REJECT

          // 跳过太短的文本（单个字符）
          if (text.length === 1) return NodeFilter.FILTER_REJECT

          // 跳过只包含纯数字和标点符号的文本（至少有一个字母才认为是有意义的文本）
          if (/^[\d\s\-\.,\!\?\.;:]+$/.test(text) && !/[a-zA-Z\u4e00-\u9fa5]/.test(text)) return NodeFilter.FILTER_REJECT

          // 跳过 script 和 style 标签内的文本
          const parent = node.parentElement
          if (!parent) return NodeFilter.FILTER_REJECT

          const tagName = parent.tagName.toLowerCase()
          if (['script', 'style', 'noscript'].includes(tagName)) {
            return NodeFilter.FILTER_REJECT
          }

          // 对于 code 和 pre 标签，我们要更加智能地处理
          // 不排除所有 code/pre 标签，而是根据内容特征判断
          if (['code', 'pre'].includes(tagName)) {
            // 检查是否是真正的代码内容（包含常见的编程语法特征）
            if (
              // 包含函数定义、类定义等语法
              /[{}()[\]]/.test(text) ||
              /[\w]+[.][\w]+/.test(text) ||  // 对象属性访问
              /["'].*["']/.test(text) ||     // 引号包围的字符串
              /[\w]+\(/.test(text) ||        // 函数调用
              /=>|->/.test(text) ||          // 箭头函数
              /\w+\s*=\s*\w+/.test(text)     // 赋值语句
            ) {
              return NodeFilter.FILTER_REJECT
            }
            // 如果不包含明显的代码特征，可能是描述性的文本，允许翻译
          }

          // 跳过已有翻译的文本（通过 data-translated 属性标记）
          if (parent.hasAttribute('data-translated')) {
            return NodeFilter.FILTER_REJECT
          }

          // 跳过已使用 i18n 的文本（包含 {{ }} 的）
          if (text.includes('{{') || text.includes('}}')) {
            return NodeFilter.FILTER_REJECT
          }

          // 确保文本节点的父元素是正常的文本容器
          if (['BUTTON', 'INPUT', 'TEXTAREA', 'SELECT'].includes(parent.tagName)) {
            return NodeFilter.FILTER_REJECT
          }

          // 只保留有意义的文本节点
          return NodeFilter.FILTER_ACCEPT
        }
      }
    )

    let node: Text | null
    while ((node = walker.nextNode() as Text | null)) {
      const text = node.textContent?.trim()
      if (text && text.length > 1) {
        const parent = node.parentElement
        if (parent) {
          results.push({ element: parent, text })
        }
      }
    }

    return results
  }

  /**
   * 翻译单个文本
   */
  const translateText = async (text: string, targetLang: string): Promise<string> => {
    try {
      // 使用翻译服务进行翻译
      const translationService = getEnvironmentTranslationService();
      const translated = await translationService.translate(text, targetLang, 'auto')
      return translated
    } catch (error) {
      console.error('Translation error for text:', text, error)
      // 翻译失败时返回原文本
      return text
    }
  }

  /**
   * 批量翻译页面文本
   */
  const translatePage = async (targetLang: string) => {
    if (isTranslating.value) return

    isTranslating.value = true
    progress.value = 0

    try {
      // 提取所有需要翻译的文本
      const textNodes = extractTextNodes()
      console.log(`Found ${textNodes.length} text nodes to translate`)

      // 清空之前的翻译
      translations.value = []

      // 逐个翻译并替换
      for (let i = 0; i < textNodes.length; i++) {
        const item = textNodes[i]
        if (!item) continue

        const { element, text } = item

        try {
          // 更新进度
          progress.value = Math.round((i / textNodes.length) * 100)

          // 翻译文本
          const translated = await translateText(text, targetLang)

          // 保存翻译记录
          translations.value.push({
            original: text,
            translated,
            element
          })

          // 替换文本 - 使用更精确的方法来替换特定文本节点
          // 遍历父元素的所有子节点，找到匹配的文本节点并替换
          const walker = document.createTreeWalker(
            element,
            NodeFilter.SHOW_TEXT,
            {
              acceptNode: (node) => {
                return node.textContent?.trim() === text.trim() ? NodeFilter.FILTER_ACCEPT : NodeFilter.FILTER_REJECT;
              }
            }
          );

          let textNode;
          while (textNode = walker.nextNode()) {
            if (textNode.textContent?.trim() === text.trim()) {
              textNode.textContent = translated;
              break; // 只替换第一个匹配的节点
            }
          }

          // 标记元素已翻译
          element.setAttribute('data-translated', 'true')
          element.setAttribute('data-original-text', text)
          element.setAttribute('data-translated-text', translated)
        } catch (error) {
          console.error('Translation error for text:', text, error)
        }

        // 避免请求过快，添加小延迟
        if (i < textNodes.length - 1) {
          await new Promise(resolve => setTimeout(resolve, 100))
        }
      }

      progress.value = 100
      console.log('Translation completed successfully')
    } catch (error) {
      console.error('Translation error:', error)
      throw error
    } finally {
      isTranslating.value = false
    }
  }

  /**
   * 恢复原始文本
   */
  const restoreOriginal = () => {
    const translatedElements = document.querySelectorAll('[data-translated="true"]')

    translatedElements.forEach((element) => {
      const originalText = element.getAttribute('data-original-text')
      const translatedText = element.getAttribute('data-translated-text')

      if (originalText && translatedText) {
        element.textContent = element.textContent?.replace(translatedText, originalText) || originalText
      }

      // 清除标记
      element.removeAttribute('data-translated')
      element.removeAttribute('data-original-text')
      element.removeAttribute('data-translated-text')
    })

    translations.value = []
    progress.value = 0
  }

  /**
   * 检测页面语言
   */
  const detectLanguage = (): string => {
    return document.documentElement.lang || navigator.language.split('-')[0] || 'en'
  }

  return {
    isTranslating,
    progress,
    translations,
    translatePage,
    restoreOriginal,
    detectLanguage,
    extractTextNodes
  }
}