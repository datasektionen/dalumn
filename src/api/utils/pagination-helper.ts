import { OrderByOption, PaginationOptions } from '@/types';
import { Request } from 'express';
import { validateOrderBy } from './validation-helper';

const MAX_ITEMS = 50;

export function getPaginationOptions<T>(
  req: Request,
  isPropertyFunc: (property: string) => boolean,
  max: number = MAX_ITEMS
): PaginationOptions<T> {
  const orderBy = getOrderBy<T>(req);
  const [skip, take] = getSkipAndTake(req, max);
  const where = getFilters<T>(req);

  validateOrderBy(orderBy, isPropertyFunc);

  return {
    orderBy,
    skip,
    take,
    where,
  };
}

export function getOrderBy<T>(req: Request): OrderByOption<T> {
  const orderBy = req.query.orderBy ? (req.query.orderBy as string) : undefined;

  if (!orderBy) return {};

  const [key, orderStr] = orderBy.split('~');
  const order = orderStr === 'desc' ? 'desc' : 'asc';

  return {
    [key]: order,
  };
}

export function getSkipAndTake(req: Request, max: number = MAX_ITEMS): [number, number] {
  let skip = req.query.skip ? parseInt(req.query.skip as string, 10) : 0;
  skip = Math.max(skip, 0);

  let take = req.query.take ? parseInt(req.query.take as string, 10) : 10;
  take = Math.min(take, max);
  take = Math.max(1, take);

  if (skip > 0) {
    take = Math.min(skip, take);
    if (skip % take !== 0) {
      take = skip / (skip % take);
    }
  }

  return [skip, take];
}

export function getFilters<T>(req: Request): Record<keyof T, string> | {} {
  return Object.keys(req.query as Record<string, any>)
    .filter((k) => !['skip', 'take', 'orderBy'].includes(k))
    .reduce((acc, key) => Object.assign(acc, { [key]: req.query[key] }), {});
}
