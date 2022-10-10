export enum PermissionsEnum {
  UserVerify = 'user.verify',
  UserBan = 'user.ban',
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

type Localization = {
  sv: string;
  en: string;
};

export const PERMISSIONS: Record<PermissionsEnum, Localization> = {
  'user.verify': {
    sv: 'Verifiera användare',
    en: 'Verify users',
  },
  'user.ban': {
    sv: 'Hantera banstatus för användare',
    en: 'Manage ban-status of users',
  },
  'user.delete': {
    sv: 'Radera användarkonton',
    en: 'Delete user accounts',
  },
  'user.manage_roles': {
    sv: 'Hantera användares roller',
    en: 'Manage user roles',
  },
  'group.create': {
    sv: 'Skapa grupper',
    en: 'Create groups',
  },
  'group.update': {
    sv: 'Uppdatera grupper',
    en: 'Update groups',
  },
  'group.delete': {
    sv: 'Radera grupper',
    en: 'Delete groups',
  },
  'group.add_users': {
    sv: 'Lägga till användare',
    en: 'Add users',
  },
  'group.remove_users': {
    sv: 'Ta bort användare',
    en: 'Remove users',
  },
  'group.handle_membership_requests': {
    sv: 'Hantera medlemskapsförfrågningar',
    en: 'Manage membership requests',
  },
  'group.manage_admins': {
    sv: 'Hantera gruppadministratörer',
    en: 'Manage group admins',
  },
  'roles.create': {
    sv: 'Skapa roller',
    en: 'Create roles',
  },
  'roles.update': {
    sv: 'Uppdatera roller',
    en: 'Update roles',
  },
  'roles.delete': {
    sv: 'Radera roller',
    en: 'Delete roles',
  },
};
