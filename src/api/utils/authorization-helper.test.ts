import { hasPermission } from './authorization-helper';

describe('hasPermission', () => {
  test('should fail if empty permissions list', () => {
    const result = hasPermission([], 'read');
    expect(result).toBe(false);
  });

  test('should fail if non-empty list without required permission', () => {
    const result = hasPermission(['write'], 'read');
    expect(result).toBe(false);
  });

  test('should succeed with list length > 1', () => {
    const result = hasPermission(['write', 'delete', 'read'], 'read');
    expect(result).toBe(true);
  });

  test('should succeed with 1 element list', () => {
    const result = hasPermission(['read'], 'read');
    expect(result).toBe(true);
  });
});
