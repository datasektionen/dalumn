import { isObjectKey } from './is-object-key';

const a = {
  name: 'Hej',
  description: 'Test',
  blabla: undefined,
  blabla2: null,
};

describe('isObjectKey', () => {
  test('should succeed if key exists', () => {
    expect(isObjectKey('name', a)).toBe(true);
  });

  test('should fail if key does not exist', () => {
    expect(isObjectKey('hello', a)).toBe(false);
  });

  test('should succeed if value undefined', () => {
    expect(isObjectKey('blabla', a)).toBe(true);
  });

  test('should succeed if value null', () => {
    expect(isObjectKey('blabla2', a)).toBe(true);
  });
});
