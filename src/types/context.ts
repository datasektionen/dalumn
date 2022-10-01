import { IEmailService } from './interfaces';

export type IRequestContext = {
  requestId: string;
  messenger: IEmailService;
};
