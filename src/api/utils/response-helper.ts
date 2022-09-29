import { PaginatedData } from '@/types';
import { Response } from 'express';

export const okResponse = (res: Response, data?: any) => {
  res.status(200).json(data);
};

export const createdResponse = (res: Response, resource: { id: string }) => {
  res.status(201).json({ id: resource.id });
};

export const noContentResponse = (res: Response) => {
  res.status(204).send();
};

export function paginatedResponse<T>(
  res: Response,
  path: string,
  paginatedData: PaginatedData<T>,
  mapper: (resource: T) => any
) {
  const { itemsPerPage, currentPage, totalItems } = paginatedData.pagination;
  const start = (currentPage - 1) * itemsPerPage;
  const end = start + itemsPerPage;
  res.header('Content-Range', `items ${start}-${end}/${totalItems}`);

  path = path.replace(/^\/?([a-z\-]*)\/?$/gi, '$1');
  const links: string[] = [];
  if (paginatedData.pagination.firstLink) links.push(`</${path}${paginatedData.pagination.firstLink}>; rel="first"`);
  if (paginatedData.pagination.nextLink) links.push(`</${path}${paginatedData.pagination.nextLink}>; rel="next"`);
  if (paginatedData.pagination.prevLink) links.push(`</${path}${paginatedData.pagination.prevLink}>; rel="prev"`);
  if (paginatedData.pagination.lastLink) links.push(`</${path}${paginatedData.pagination.lastLink}>; rel="last"`);
  res.header('Link', links.join(', '));

  const data = paginatedData.data.map(mapper);

  return okResponse(res, data);
}
