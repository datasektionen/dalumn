import { uuid } from '@/common';
import { GroupRepository } from '@/data';
import { IContext } from '@/service';
import { Request, Response } from 'express';

export class Context implements IContext {
  public requestId: string;

  constructor(private req: Request, private res: Response) {
    this.requestId = req.get('X-Request-Id') ?? uuid();
  }

  public get repositories(): IContext['repositories'] {
    return {
      group: new GroupRepository(),
    };
  }
}
