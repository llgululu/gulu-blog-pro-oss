// 动效偏好工具：用户系统开启“减少动态效果”时，装饰性动画应停用。
export function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined'
    && !!window.matchMedia
    && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}
