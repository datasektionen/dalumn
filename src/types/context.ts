import { IEmailService } from './interfaces';

export type IRequestContext = {
  requestId: string;
  messenger: IEmailService;
  userId: string;
  userVerified: boolean;
  userPermissions: string[];
};
