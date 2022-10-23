import { ALL_PERMISSIONS, INewRole, IPartialUpdateRole, IRole, IUpdateRole, PermissionsEnum, RoleDto } from '@/types';
import { isObjectKey } from '@/utils';

export class RoleMapper {
  public static toRoleDto(role: IRole): RoleDto {
    return {
      id: role.id,
      name: role.name,
      description: role.description,
      createdAt: role.createdAt,
      updatedAt: role.updatedAt,
      permissions: role.permissions,
    };
  }

  public static newRole(): IRole {
    return {
      id: '',
      name: '',
      description: '',
      createdAt: new Date(),
      updatedAt: new Date(),
      permissions: [],
    };
  }

  public static preProcess({ description, name, permissions }: INewRole | IUpdateRole): INewRole | IUpdateRole {
    return {
      description: description?.trim(),
      name: name?.trim(),
      // Only keep legal permissions. Remove duplicates
      permissions: [...new Set(permissions.filter((p) => ALL_PERMISSIONS.includes(p as PermissionsEnum)))],
    };
  }

  public static partialPreProcess({ description, name, permissions }: IPartialUpdateRole): IPartialUpdateRole {
    return {
      name: name?.trim(),
      description: description?.trim(),
      permissions: permissions
        ? [...new Set(permissions.filter((p) => ALL_PERMISSIONS.includes(p as PermissionsEnum)))]
        : undefined,
    };
  }

  // https://stackoverflow.com/a/11040508
  public static isProperty(property: string): boolean {
    return isObjectKey(property, RoleMapper.newRole());
  }
}
