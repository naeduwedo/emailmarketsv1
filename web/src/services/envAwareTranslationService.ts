import { envConfig } from '@/config/env';
import type { TranslationConfig, TranslationService } from './translationService';
import { createTranslationService, defaultTranslationConfig } from './translationService';

/**
 * 获取当前环境配置的翻译服务
 * 优先使用环境变量配置，如果禁用则返回原样返回的服务
 */
export function getEnvironmentTranslationService(): TranslationService {
    if (!envConfig.FEATURE_TRANSLATION_ENABLED) {
        // 如果翻译功能被禁用，创建一个直接返回原文本的服务
        return {
            translate: async (text: string, _targetLang: string, _sourceLang: string = 'auto'): Promise<string> => text,
            translateBatch: async (texts: string[], _targetLang: string, _sourceLang: string = 'auto'): Promise<string[]> => texts
        } as TranslationService;
    }

    // 使用环境变量配置的默认翻译配置
    const envAwareConfig: TranslationConfig = {
        provider: defaultTranslationConfig.provider,
        apiUrl: envConfig.TRANSLATION_API_URL,
        apiKey: defaultTranslationConfig.apiKey  // preserve any existing apiKey
    };

    return createTranslationService(envAwareConfig);
}

/**
 * 获取环境配置的翻译配置对象
 */
export function getTranslationConfig(): TranslationConfig {
    return {
        provider: defaultTranslationConfig.provider,
        apiUrl: envConfig.TRANSLATION_API_URL,
        apiKey: defaultTranslationConfig.apiKey  // preserve any existing apiKey
    };
}

// 导出默认的环境感知翻译服务实例
export const envAwareTranslationService = getEnvironmentTranslationService();