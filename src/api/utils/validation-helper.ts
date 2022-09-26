import { BadRequestError } from '@/common';
import { OrderByOption } from '@/types';

export function validateOrderBy<T>(orderBy: OrderByOption<T>, isPropertyFunc: (property: string) => boolean) {
  for (const key of Object.keys(orderBy)) {
    if (!isPropertyFunc(key)) {
      throw new BadRequestError(`Invalid orderBy key: ${key}`);
    }
  }
}
