import { IEmailService } from './interfaces';

export type IRequestContext = {
  requestId: string;
  messenger: IEmailService;
  userId: string;
  userVerified: boolean;
  userBanned: boolean;
  userPermissions: string[];
};
