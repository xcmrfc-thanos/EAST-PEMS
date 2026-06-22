export const normalizeDictOptions = (options = [], fallback = []) => {
  const source = Array.isArray(options) && options.length ? options : fallback;
  return source
    .map((item) => {
      if (typeof item === 'string') {
        return { label: item, value: item, dictSort: 0 };
      }
      const label = item?.dictLabel ?? item?.label ?? item?.value ?? '';
      const value = item?.dictValue ?? item?.value ?? item?.label ?? '';
      const dictSort = Number(item?.dictSort ?? item?.sort ?? 0);
      return { label, value, dictSort };
    })
    .filter((item) => item.label !== '' && item.value !== '')
    .sort((a, b) => a.dictSort - b.dictSort || String(a.value).localeCompare(String(b.value)));
};

export const getDictLabel = (options = [], value, fallback = '-') => {
  const matched = options.find((item) => String(item.value) === String(value));
  return matched ? matched.label : fallback;
};
