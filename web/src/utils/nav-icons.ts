// 内置导航图标库：常用线条图标（lucide 风格）+ 品牌/社交图标（simple-icons，CC0）。
// icon 字段的存储约定：
//   - 内置线条图标：裸 key，如 "home"
//   - 内置品牌图标："si:" 前缀 key，如 "si:github"
//   - 自定义图片：以 "/" 或 "http(s)://" 开头的 URL（上传或外链）
//   - 兼容旧数据：其余内容按 SVG path 渲染
import { ICON_PATHS } from './icons'
import {
  siAlipay,
  siBilibili,
  siDiscord,
  siDocker,
  siGithub,
  siGitee,
  siInstagram,
  siJuejin,
  siKuaishou,
  siMastodon,
  siNeteasecloudmusic,
  siPinterest,
  siReddit,
  siSinaweibo,
  siSpotify,
  siStackoverflow,
  siSteam,
  siTaobao,
  siTelegram,
  siThreads,
  siTiktok,
  siWechat,
  siX,
  siXiaohongshu,
  siYoutube,
  siZhihu,
} from 'simple-icons'

export interface NavIconPreset {
  key: string
  label: string
  path: string
}

export const NAV_ICON_PRESETS: NavIconPreset[] = [
  { key: 'home', label: '首页', path: 'M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z M9 22V12h6v10' },
  { key: 'articles', label: '文章', path: 'M4 4h16v4H4zM4 10h16v10H4z' },
  { key: 'file', label: '文档', path: 'M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8zM14 2v6h6M16 13H8M16 17H8M10 9H8' },
  { key: 'folder', label: '分类', path: 'M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z' },
  { key: 'tag', label: '标签', path: 'M20.59 13.41l-7.17 7.17a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.83zM7 7h.01' },
  { key: 'user', label: '关于', path: 'M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2M12 3a4 4 0 1 0 0 8 4 4 0 0 0 0-8z' },
  { key: 'search', label: '搜索', path: ICON_PATHS.search },
  { key: 'link', label: '链接', path: 'M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71' },
  { key: 'external', label: '外链', path: 'M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6M15 3h6v6M10 14L21 3' },
  { key: 'mail', label: '邮件', path: 'M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2zM22 6l-10 7L2 6' },
  { key: 'rss', label: '订阅', path: 'M4 11a9 9 0 0 1 9 9M4 4a16 16 0 0 1 16 16M6 19a1 1 0 1 0 0-2 1 1 0 0 0 0 2z' },
  { key: 'image', label: '图片', path: 'M4 16l4.586-4.586a2 2 0 0 1 2.828 0L16 16m-2-2l1.586-1.586a2 2 0 0 1 2.828 0L20 14m-6-6h.01M6 20h12a2 2 0 0 0 2-2V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2z' },
  { key: 'heart', label: '收藏', path: ICON_PATHS.heart },
  { key: 'star', label: '星标', path: 'M12 2l3.09 6.26L22 9.27l-5 4.87 1.18 6.88L12 17.77l-6.18 3.25L7 14.14 2 9.27l6.91-1.01z' },
  { key: 'book', label: '书架', path: 'M4 19.5A2.5 2.5 0 0 1 6.5 17H20M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z' },
  { key: 'github', label: '代码', path: 'M16 18l6-6-6-6M8 6l-6 6 6 6' },
  { key: 'coffee', label: '生活', path: 'M18 8h1a4 4 0 0 1 0 8h-1M2 8h16v9a4 4 0 0 1-4 4H6a4 4 0 0 1-4-4V8zM6 1v3M10 1v3M14 1v3' },
  { key: 'message', label: '留言', path: ICON_PATHS.message },
  { key: 'video', label: '视频', path: 'm16 13 5.223 3.482a.5.5 0 0 0 .777-.416V7.87a.5.5 0 0 0-.752-.432L16 10.5 M4 6H14A2 2 0 0 1 16 8V16A2 2 0 0 1 14 18H4A2 2 0 0 1 2 16V8A2 2 0 0 1 4 6Z' },
  { key: 'music', label: '音乐', path: 'M9 18V5l12-2v13 M3 18a3 3 0 1 0 6 0a3 3 0 1 0 -6 0 M15 16a3 3 0 1 0 6 0a3 3 0 1 0 -6 0' },
  { key: 'camera', label: '摄影', path: 'M13.997 4a2 2 0 0 1 1.76 1.05l.486.9A2 2 0 0 0 18.003 7H20a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2h1.997a2 2 0 0 0 1.759-1.048l.489-.904A2 2 0 0 1 10.004 4z M9 13a3 3 0 1 0 6 0a3 3 0 1 0 -6 0' },
  { key: 'gamepad', label: '游戏', path: 'M6 11L10 11 M8 9L8 13 M15 12L15.01 12 M18 10L18.01 10 M17.32 5H6.68a4 4 0 0 0-3.978 3.59c-.006.052-.01.101-.017.152C2.604 9.416 2 14.456 2 16a3 3 0 0 0 3 3c1 0 1.5-.5 2-1l1.414-1.414A2 2 0 0 1 9.828 16h4.344a2 2 0 0 1 1.414.586L17 18c.5.5 1 1 2 1a3 3 0 0 0 3-3c0-1.545-.604-6.584-.685-7.258-.007-.05-.011-.1-.017-.151A4 4 0 0 0 17.32 5z' },
  { key: 'shopping', label: '购物', path: 'M16 10a4 4 0 0 1-8 0 M3.103 6.034h17.794 M3.4 5.467a2 2 0 0 0-.4 1.2V20a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6.667a2 2 0 0 0-.4-1.2l-2-2.667A2 2 0 0 0 17 2H7a2 2 0 0 0-1.6.8z' },
  { key: 'plane', label: '旅行', path: 'M17.8 19.2 16 11l3.5-3.5C21 6 21.5 4 21 3c-1-.5-3 0-4.5 1.5L13 8 4.8 6.2c-.5-.1-.9.1-1.1.5l-.3.5c-.2.5-.1 1 .3 1.3L9 12l-2 3H4l-1 1 3 2 2 3 1-1v-3l3-2 3.5 5.3c.3.4.8.5 1.3.3l.5-.2c.4-.3.6-.7.5-1.2z' },
  { key: 'study', label: '学习', path: 'M21.42 10.922a1 1 0 0 0-.019-1.838L12.83 5.18a2 2 0 0 0-1.66 0L2.6 9.08a1 1 0 0 0 0 1.832l8.57 3.908a2 2 0 0 0 1.66 0z M22 10v6 M6 12.5V16a6 3 0 0 0 12 0v-3.5' },
  { key: 'pen', label: '写作', path: ICON_PATHS.pen },
  { key: 'rocket', label: '项目', path: 'M12 15v5s3.03-.55 4-2c1.08-1.62 0-5 0-5 M4.5 16.5c-1.5 1.26-2 5-2 5s3.74-.5 5-2c.71-.84.7-2.13-.09-2.91a2.18 2.18 0 0 0-2.91-.09 M9 12a22 22 0 0 1 2-3.95A12.88 12.88 0 0 1 22 2c0 2.72-.78 7.5-6 11a22.4 22.4 0 0 1-4 2z M9 12H4s.55-3.03 2-4c1.62-1.08 5 .05 5 .05' },
  { key: 'globe', label: '网站', path: 'M2 12a10 10 0 1 0 20 0a10 10 0 1 0 -20 0 M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20 M2 12h20' },
  { key: 'send', label: '纸飞机', path: 'M14.536 21.686a.5.5 0 0 0 .937-.024l6.5-19a.496.496 0 0 0-.635-.635l-19 6.5a.5.5 0 0 0-.024.937l7.93 3.18a2 2 0 0 1 1.112 1.11z M21.854 2.147l-10.94 10.939' },
  { key: 'phone', label: '手机', path: 'M7 2H17A2 2 0 0 1 19 4V20A2 2 0 0 1 17 22H7A2 2 0 0 1 5 20V4A2 2 0 0 1 7 2Z M12 18h.01' },
  { key: 'terminal', label: '终端', path: 'M12 19h8 M4 17l6-6-6-6' },
  { key: 'gift', label: '礼物', path: 'M12 7v14 M20 11v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-8 M7.5 7a1 1 0 0 1 0-5A4.8 8 0 0 1 12 7a4.8 8 0 0 1 4.5-5 1 1 0 0 1 0 5 M4 7H20A1 1 0 0 1 21 8V10A1 1 0 0 1 20 11H4A1 1 0 0 1 3 10V8A1 1 0 0 1 4 7Z' },
  { key: 'play', label: '播放', path: ICON_PATHS.play },
]

// 品牌/社交图标（simple-icons，填充式单色 path），key 统一带 "si:" 前缀避免与线条图标冲突
export const BRAND_ICON_PRESETS: NavIconPreset[] = [
  { key: 'si:github', label: 'GitHub', path: siGithub.path },
  { key: 'si:gitee', label: 'Gitee', path: siGitee.path },
  { key: 'si:weibo', label: '微博', path: siSinaweibo.path },
  { key: 'si:wechat', label: '微信', path: siWechat.path },
  { key: 'si:bilibili', label: '哔哩哔哩', path: siBilibili.path },
  { key: 'si:zhihu', label: '知乎', path: siZhihu.path },
  { key: 'si:xiaohongshu', label: '小红书', path: siXiaohongshu.path },
  { key: 'si:taobao', label: '淘宝', path: siTaobao.path },
  { key: 'si:alipay', label: '支付宝', path: siAlipay.path },
  { key: 'si:kuaishou', label: '快手', path: siKuaishou.path },
  { key: 'si:tiktok', label: '抖音 TikTok', path: siTiktok.path },
  { key: 'si:x', label: 'X', path: siX.path },
  { key: 'si:telegram', label: 'Telegram', path: siTelegram.path },
  { key: 'si:discord', label: 'Discord', path: siDiscord.path },
  { key: 'si:youtube', label: 'YouTube', path: siYoutube.path },
  { key: 'si:instagram', label: 'Instagram', path: siInstagram.path },
  { key: 'si:mastodon', label: 'Mastodon', path: siMastodon.path },
  { key: 'si:threads', label: 'Threads', path: siThreads.path },
  { key: 'si:reddit', label: 'Reddit', path: siReddit.path },
  { key: 'si:pinterest', label: 'Pinterest', path: siPinterest.path },
  { key: 'si:music', label: '网易云音乐', path: siNeteasecloudmusic.path },
  { key: 'si:juejin', label: '掘金', path: siJuejin.path },
  { key: 'si:stackoverflow', label: 'Stack Overflow', path: siStackoverflow.path },
  { key: 'si:steam', label: 'Steam', path: siSteam.path },
  { key: 'si:spotify', label: 'Spotify', path: siSpotify.path },
  { key: 'si:docker', label: 'Docker', path: siDocker.path },
]

const presetMap = new Map(NAV_ICON_PRESETS.map((preset) => [preset.key, preset.path]))
const brandMap = new Map(BRAND_ICON_PRESETS.map((preset) => [preset.key, preset.path]))

export const BRAND_ICON_PREFIX = 'si:'

export function isBrandIcon(icon: string): boolean {
  return icon.startsWith(BRAND_ICON_PREFIX)
}

export function navIconPath(icon: string): string | null {
  return presetMap.get(icon) ?? null
}

export function brandIconPath(icon: string): string | null {
  return brandMap.get(icon) ?? null
}

export function isImageIcon(icon: string): boolean {
  return icon.startsWith('/') || /^https?:\/\//i.test(icon)
}
