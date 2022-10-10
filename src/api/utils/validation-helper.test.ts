import { BadRequestError } from '@/common';
import { validateOrderBy } from './validation-helper';

type A = {
  name: string;
  age: number;
};

describe('validateOrderBy', () => {
  const testFunc = (property: string) => property === 'name' || property === 'age';

  test('should fail with invalid orderBy key', () => {
    expect(() => validateOrderBy<A>({ aaa: 'asc' }, testFunc)).toThrow();
  });

  test('should throw BadRequestError', () => {
    expect(() => validateOrderBy<A>({ aaa: 'desc' }, testFunc)).toThrowError(BadRequestError);
  });

  test('should succeed with valid key', () => {
    expect(() => validateOrderBy<A>({ name: 'asc' }, testFunc)).not.toThrow();
  });
});
