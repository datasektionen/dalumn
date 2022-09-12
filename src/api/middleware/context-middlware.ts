import { NextFunction, Request, Response } from 'express';
import httpContext from 'express-http-context';
import { Context } from '../context';

export const setContextMiddleware = () => {
  return (req: Request, res: Response, next: NextFunction) => {
    httpContext.ns.bindEmitter(req);
    httpContext.ns.bindEmitter(res);

    const context = new Context(req, res);

    httpContext.set('context', context);
    next();
  };
};

export const contextMiddleware = () => httpContext.middleware;
