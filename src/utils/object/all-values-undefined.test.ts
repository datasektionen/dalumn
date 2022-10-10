import { allValuesUndefined } from './all-values-undefined';

describe('allValuesUndefined', () => {
  test('should succeed if empty object', () => {
    expect(allValuesUndefined({})).toBe(true);
  });

  test('should succeed if object with one value undefined', () => {
    expect(allValuesUndefined({ a: undefined })).toBe(true);
  });

  test('should fail if object with one value as string', () => {
    expect(allValuesUndefined({ a: 'hello' })).toBe(false);
  });

  test('should fail if object with one string and one undefined', () => {
    expect(allValuesUndefined({ a: 'hello', b: undefined })).toBe(false);
  });

  test('should succeed with many values', () => {
    expect(allValuesUndefined({ a: undefined, b: undefined, c: undefined })).toBe(true);
  });

  // !0 <=> true
  test('should fail with number 0', () => {
    expect(allValuesUndefined({ a: 0 })).toBe(false);
  });
});
