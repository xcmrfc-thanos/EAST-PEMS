/**
 * 规范化字典选项，保持接口返回顺序（与数据库 dict_sort 一致，不在前端重排）。
 */
export const normalizeDictOptions = (options = [], fallback = []) => {
  const source = Array.isArray(options) && options.length ? options : fallback;
  return source
    .map((item) => {
      if (typeof item === 'string') {
        return { label: item, value: item };
      }
      const label = item?.dictLabel ?? item?.label ?? item?.value ?? '';
      const value = item?.dictValue ?? item?.value ?? item?.label ?? '';
      return { label, value };
    })
    .filter((item) => item.label !== '' && item.value !== '');
};

export const getDictLabel = (options = [], value, fallback = '-') => {
  const matched = options.find((item) => String(item.value) === String(value));
  return matched ? matched.label : fallback;
};
