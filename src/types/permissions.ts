export enum PERMISSION_KEYS {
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
  RoleRead = 'roles.read',
  RoleUpdate = 'roles.update',
  RoleDelete = 'roles.delete',
}

// TODO: Get values of PERMISSIONKEYS
export const PERMISSIONS = Object.values(PERMISSION_KEYS);
