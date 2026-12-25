import { ElMessage } from 'element-plus'
import 'element-plus/es/components/message/style/css'

// 统一的图片上传前置校验（品牌 Logo / SPU 图片共用）：
// 仅允许 jpg / png，且大小不超过 800KB。
export function beforeImageUpload(raw: File): boolean {
  if (!['image/jpeg', 'image/png'].includes(raw.type)) {
    ElMessage.error('只能上传 jpg / png 图片')
    return false
  }
  if (raw.size / 1024 > 800) {
    ElMessage.error('图片大小不能超过 800KB')
    return false
  }
  return true
}
