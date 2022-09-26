import { PaginatedData, PaginationOptions } from '@/types';
import { isEmpty } from 'lodash';

export function paginate<T>(data: T[], count: number, options: PaginationOptions<T>): PaginatedData<T> {
  const { skip, take } = options;

  const currentPage = skip === 0 ? 1 : Math.floor(skip / take) + 1;
  const totalPages = Math.ceil(count / take);
  const pagination = {
    data: data,
    pagination: {
      items: data.length,
      totalItems: count,
      itemsPerPage: take,
      currentPage,
      totalPages,
      nextLink: skip + take < count ? generateLink({ ...options, skip: skip + take }) : undefined,
      prevLink: skip - take >= 0 ? generateLink({ ...options, skip: skip - take }) : undefined,
      firstLink: generateLink({ ...options, skip: 0 }),
      lastLink: generateLink({ ...options, skip: skip + take * (totalPages - 1) }),
    },
  };

  return {
    ...pagination,
  };
}

function generateLink<T>(options: PaginationOptions<T>) {
  const { skip, take, orderBy, where } = options;
  let link = `?skip=${skip}&take=${take}`;

  if (!isEmpty(where)) {
    link += Object.entries(where as object)
      .map(([key, value]) => `&${key}=${value}`)
      .join('');
  }

  // Add order by params
  if (!isEmpty(orderBy)) {
    link += Object.entries(orderBy) // is either an object with one key-value-pair or empty
      .map(([key, order]) => `&orderBy=${key}~${order}`)
      .join('');
  }

  return link;
}
