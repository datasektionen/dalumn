import { IEmailService } from './interfaces';
import { Permission, Permissions } from './permissions';

export type IRequestContext = {
  requestId: string;
  messenger: IEmailService;
  userId: string;
  userVerified: boolean;
  userBanned: boolean;
  userPermissions: Permissions;
  hasPermission: (permission: Permission) => boolean;
};
