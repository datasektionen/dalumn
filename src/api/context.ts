import { uuid } from '@/common';
import { IContext } from '@/types';
import { Request, Response } from 'express';

export class Context implements IContext {
  public requestId: string;

  constructor(private req: Request, private res: Response) {
    this.requestId = req.get('X-Request-Id') ?? uuid();
  }
}
