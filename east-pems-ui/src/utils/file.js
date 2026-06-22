/**
 * 将相对路径转为可访问的完整 URL。
 */
export function buildFileUrl(path) {
  if (!path) return '';
  if (/^https?:\/\//i.test(path)) return path;
  const base = import.meta.env.VITE_APP_BASE_URL || window.location.origin;
  const origin = /^https?:\/\//i.test(base)
    ? base
    : `${window.location.origin}${base.startsWith('/') ? base : `/${base}`}`;
  return new URL(path.startsWith('/') ? path : `/${path}`, origin).toString();
}

/**
 * 格式化文件大小为人类可读字符串。
 */
export function formatFileSize(size) {
  const value = Number(size || 0);
  if (value <= 0) return '-';
  if (value < 1024) return `${value} B`;
  if (value < 1024 * 1024) return `${(value / 1024).toFixed(1)} KB`;
  return `${(value / (1024 * 1024)).toFixed(2)} MB`;
}

/**
 * 校验文件扩展名是否在允许列表中。
 */
export function validateFileExtension(file, accept) {
  if (!accept) return true;
  const ext = `.${(file.name.split('.').pop() || '').toLowerCase()}`;
  const allowed = accept
    .split(',')
    .map((item) => item.trim().toLowerCase())
    .filter(Boolean);
  return allowed.some((item) => item === ext || item === file.type);
}

/**
 * 根据文件名或路径推断预览类型。
 */
export function guessPreviewType(fileName, filePath) {
  const source = `${fileName || ''} ${filePath || ''}`.toLowerCase();
  if (/\.(pdf)(\?|$)/i.test(source)) return 'pdf';
  if (/\.(png|jpe?g|gif|webp|bmp)(\?|$)/i.test(source)) return 'image';
  return 'other';
}
