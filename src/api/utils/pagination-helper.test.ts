import { getFilters, getOrderBy, getSkipAndTake } from './pagination-helper';

describe('getSkipAndTake', () => {
  test('should parse skip from query', () => {
    const req = { query: { skip: 10, take: 5 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(skip).toBe(10);
  });

  test('should parse take from query', () => {
    const req = { query: { skip: 30, take: 15 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(take).toBe(15);
  });

  test('should parse skip and take from query', () => {
    const req = { query: { skip: 18, take: 9 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(skip + take).toBe(27);
  });

  test('should not allow skip lower than 0', () => {
    const req = { query: { skip: -1, take: 10 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(skip).toBe(0);
  });

  test('should not allow take lower than 1', () => {
    const req = { query: { skip: 0, take: 0 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(take).toBe(10); // will set to 10 because 0 is interpreted as not set => use default
  });

  test('should not allow take lower than 0', () => {
    const req = { query: { skip: 0, take: -5 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(take).toBe(1);
  });

  test('should not allow take larger than 50', () => {
    const req = { query: { skip: 200, take: 100 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(take).toBe(50);
  });

  test('should reduce take to be a multiplier of skip', () => {
    const req = { query: { skip: 30, take: 100 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(take).toBe(30);
  });

  test('should increase take to be a multiplier of skip', () => {
    const req = { query: { skip: 27, take: 8 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(take).toBe(9);
  });

  test('should be able to get one item', () => {
    const req = { query: { skip: 0, take: 1 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(take).toBe(1);
  });

  test('should set default skip', () => {
    const req = { query: { skip: undefined, take: 5 } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(skip).toBe(0);
  });

  test('should set default take', () => {
    const req = { query: { skip: 0, take: undefined } };
    const [skip, take] = getSkipAndTake(req as any);
    expect(take).toBe(10);
  });
});

describe('getFilters', () => {
  test('should succeed', () => {
    const where = getFilters({ query: { name: 'Obi Wan' } } as any);
    expect(where).toStrictEqual({ name: 'Obi Wan' });
  });

  test('should filter "skip", "take" or "orderBy"', () => {
    const where = getFilters({ query: { name: 'Obi Wan', skip: 'a', take: 'b', orderBy: 'c' } } as any);
    expect(where).toStrictEqual({ name: 'Obi Wan' });
  });
});

describe('getOrderBy', () => {
  test('should succeed with valid string', () => {
    const order = getOrderBy({ query: { orderBy: 'name~asc' } } as any);
    expect(order).toStrictEqual({ name: 'asc' });
    const order2 = getOrderBy({ query: { orderBy: 'name~desc' } } as any);
    expect(order2).toStrictEqual({ name: 'desc' });
  });

  test('should return {} when no orderBy key', () => {
    const order = getOrderBy({ query: {} } as any);
    expect(order).toStrictEqual({});
  });

  test('should return "asc" when invalid sort order', () => {
    const order = getOrderBy<{ name: string }>({ query: { orderBy: 'name~hello' } } as any);
    expect((order as any).name).toBe('asc');
  });
});
