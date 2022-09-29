export type PaginationOptions<T> = {
  skip: number;
  take: number;
  orderBy: OrderByOption<T>;
  where: T | {};
};

export type OrderByOption<K> = Record<keyof K, 'asc' | 'desc'> | {};

export type SearchPaginationOptions<T> = {
  search: string;
} & Omit<PaginationOptions<T>, 'where'>;
