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
