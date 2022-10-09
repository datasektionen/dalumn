export enum PermissionsEnum {
  UserVerify = 'user.verify',
  UserBan = 'user.ban',
  UserRevokeBan = 'user.revoke_ban',
  UserDelete = 'user.delete',
  UserManageRoles = 'user.manage_roles',
  GroupCreate = 'group.create',
  GroupUpdate = 'group.update',
  GroupDelete = 'group.delete',
  GroupAddUsers = 'group.add_users',
  GroupRemoveUsers = 'group.remove_users',
  GroupHandleMembershipRequests = 'group.handle_membership_requests',
  GroupManageAdmins = 'group.manage_admins',
  RoleCreate = 'roles.create',
  RoleUpdate = 'roles.update',
  RoleDelete = 'roles.delete',
}

export type Permission = `${PermissionsEnum}`;
export type Permissions = Permission[];

export const ALL_PERMISSIONS = Object.values(PermissionsEnum);
