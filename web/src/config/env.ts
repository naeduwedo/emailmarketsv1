/**
 * Environment Configuration
 * Handles environment variables for the web project
 */

interface EnvConfig {
    API_BASE_URL: string;
    APP_TITLE: string;
    I18N_LOCALE: string;
    I18N_FALLBACK_LOCALE: string;
    TRANSLATION_API_URL: string;
    FEATURE_TRANSLATION_ENABLED: boolean;
    FEATURE_ANIMATION_ENABLED: boolean;
}

// Helper function to get environment variables with fallbacks
const getEnvVar = (key: string, defaultValue: any): any => {
    // Access Vite environment variables through import.meta.env
    const viteValue = (import.meta as any)?.env?.[key];

    const value = viteValue !== undefined ? viteValue : defaultValue;

    // Convert string booleans to actual booleans
    if (typeof value === 'string' && (value.toLowerCase() === 'true' || value.toLowerCase() === 'false')) {
        return value.toLowerCase() === 'true';
    }

    return value;
};

export const envConfig: EnvConfig = {
    API_BASE_URL: getEnvVar('VITE_API_BASE_URL', import.meta.env.PROD ? '' : 'http://localhost:8888/api'),
    APP_TITLE: getEnvVar('VITE_APP_TITLE', 'AideCMS Web'),
    I18N_LOCALE: getEnvVar('VITE_I18N_LOCALE', 'en'),
    I18N_FALLBACK_LOCALE: getEnvVar('VITE_I18N_FALLBACK_LOCALE', 'en'),
    TRANSLATION_API_URL: getEnvVar('VITE_TRANSLATION_API_URL', 'https://libretranslate.de/translate'),
    FEATURE_TRANSLATION_ENABLED: getEnvVar('VITE_FEATURE_TRANSLATION_ENABLED', true),
    FEATURE_ANIMATION_ENABLED: getEnvVar('VITE_FEATURE_ANIMATION_ENABLED', true),
};
