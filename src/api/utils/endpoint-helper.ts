import { NextFunction, Request, Response } from 'express';

export const endpoint = (endpointFn: (req: Request, res: Response) => Promise<any>) => {
  return (req: Request, res: Response, next: NextFunction) => {
    endpointFn(req, res).catch((error) => next(error));
  };
};
