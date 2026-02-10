import { defineStore } from 'pinia'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'

// Global callback registry for locale changes
const localeChangeCallbacks: Array<(newLocale: string) => void> = [];

export const registerLocaleChangeCallback = (callback: (newLocale: string) => void) => {
  localeChangeCallbacks.push(callback);
};

export const unregisterLocaleChangeCallback = (callback: (newLocale: string) => void) => {
  const index = localeChangeCallbacks.indexOf(callback);
  if (index > -1) {
    localeChangeCallbacks.splice(index, 1);
  }
};

export const useLocaleStore = defineStore('locale', () => {
  const { locale } = useI18n()
  const currentLocale = ref(locale.value)

  const setLocale = (newLocale: string) => {
    const oldLocale = currentLocale.value;
    currentLocale.value = newLocale
    locale.value = newLocale
    localStorage.setItem('locale', newLocale)
    document.documentElement.lang = newLocale

    // Execute registered callbacks when locale changes
    if (oldLocale !== newLocale) {
      console.log('Locale changed from', oldLocale, 'to', newLocale);
      console.log('Executing', localeChangeCallbacks.length, 'registered callbacks');
      localeChangeCallbacks.forEach((callback, index) => {
        console.log('Executing callback', index + 1);
        callback(newLocale);
      });
    }
  }

  const toggleLocale = () => {
    const newLocale = currentLocale.value === 'zh' ? 'en' : 'zh'
    setLocale(newLocale)
  }

  return {
    currentLocale,
    setLocale,
    toggleLocale
  }
})
