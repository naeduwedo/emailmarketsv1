import { ElMessage } from 'element-plus'

export interface ApiError {
  message?: string
  error?: string
  response?: {
    data?: {
      message?: string
      error?: string
    }
  }
}

export function handleApiError(error: unknown, defaultMessage: string = '操作失败'): void {
  let message = defaultMessage
  
  if (error && typeof error === 'object') {
    const err = error as ApiError
    if (err.response?.data?.message) {
      message = err.response.data.message
    } else if (err.response?.data?.error) {
      message = err.response.data.error
    } else if (err.message) {
      message = err.message
    } else if (err.error) {
      message = err.error
    }
  }
  
  if (typeof error === 'string') {
    message = error
  }
  
  ElMessage.error(message)
}

export function handleApiSuccess(message: string = '操作成功'): void {
  ElMessage.success(message)
}

export function isCancelError(error: unknown): boolean {
  return error === 'cancel' || (error as any)?.message === 'cancel'
}
