import { IContext } from '@/service';
import httpContext from 'express-http-context';

export const getContext = (): IContext => {
  return httpContext.get('context') as IContext;
};
