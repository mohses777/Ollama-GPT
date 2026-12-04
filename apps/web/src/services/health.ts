import { healthSchema } from './schemas'
import { request } from './http'

export const getHealth = () => request('/health', healthSchema)
