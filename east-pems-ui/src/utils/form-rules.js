/**
 * 金额字段校验：允许 0，不允许 undefined / null / 空字符串。
 */
export const amountRule = (message = '请输入金额') => ({
  validator: (value, callback) => {
    if (value === undefined || value === null || value === '') {
      callback(message);
      return;
    }
    callback();
  },
});
