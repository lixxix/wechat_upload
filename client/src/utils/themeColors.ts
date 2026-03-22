// Theme color mapping - extracted from each theme's CSS
// Used as fallback when cover images fail to load

export const themeColors: Record<number, string> = {
  1: '#ef7070',   // 橙心 - rgb(239, 112, 96)
  2: '#5c5c5c',   // 墨黑
  3: '#773098',   // 姹紫
  4: '#47c1a8',   // 嫩青 - rgb(71, 193, 168)
  5: '#35b378',   // 绿意
  6: '#f83929',   // 红绯 - rgb(248, 57, 41)
  7: '#ff3502',   // WeChat-Format
  8: '#5b9bf8',   // 蓝莹 - hsl(216, 100%, 68%) approximated
  9: '#0e88eb',   // 科技蓝
  10: '#009688',  // 兰青
  11: '#ffb11b',  // 山吹
  12: '#3c70c6',  // 前端之巅同款 - rgb(60, 112, 198)
  13: '#212122',  // 极客黑 - rgb(33, 33, 34)
  14: '#3e64ff',  // 简
  15: '#c9a5fc',  // 蔷薇紫 - #DEC6FB light purple
  16: '#48b378',  // 萌绿
  17: '#40B8FA',  // 全栈蓝
};

export function getThemeColor(themeId: number): string {
  return themeColors[themeId] || '#6b7280'; // Default gray
}
