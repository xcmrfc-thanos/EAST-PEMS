const lastAutoCodeState = new Map();

const pad2 = (value) => String(value).padStart(2, '0');

export const buildAutoCode = (prefix, date = new Date(), suffix = 0) => {
  const stamp = [
    date.getFullYear(),
    pad2(date.getMonth() + 1),
    pad2(date.getDate()),
    pad2(date.getHours()),
    pad2(date.getMinutes()),
    pad2(date.getSeconds()),
  ].join('');
  const base = `${prefix}_${stamp}`;
  return suffix > 0 ? `${base}_${pad2(suffix)}` : base;
};

export const nextAutoCode = (prefix, date = new Date()) => {
  const stamp = [
    date.getFullYear(),
    pad2(date.getMonth() + 1),
    pad2(date.getDate()),
    pad2(date.getHours()),
    pad2(date.getMinutes()),
    pad2(date.getSeconds()),
  ].join('');
  const state = lastAutoCodeState.get(prefix);
  const nextSuffix = state && state.stamp === stamp ? state.suffix + 1 : 0;
  lastAutoCodeState.set(prefix, { stamp, suffix: nextSuffix });
  return buildAutoCode(prefix, date, nextSuffix);
};

export const resetAutoCode = (prefix) => {
  if (prefix) {
    lastAutoCodeState.delete(prefix);
    return;
  }
  lastAutoCodeState.clear();
};
