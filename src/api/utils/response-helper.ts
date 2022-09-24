import { Response } from 'express';

export const okResponse = (res: Response, data?: any) => {
  res.status(200).json(data);
};
