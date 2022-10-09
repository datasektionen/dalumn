// Returns true if all values are undefined. Returns false if at least one key is not undefined
// TODO: Testing
export const allValuesUndefined = (data: object): boolean => {
  return Object.values(data).every((k) => {
    return !k;
  });
};
