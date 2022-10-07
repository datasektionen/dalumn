import { INewRole, IRole, IUpdateRole, RoleDto } from '@/types';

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

  public static toRole(roleDto: RoleDto): IRole {
    return {
      id: roleDto.id,
      name: roleDto.name,
      description: roleDto.description,
      createdAt: roleDto.createdAt,
      updatedAt: roleDto.updatedAt,
      permissions: roleDto.permissions,
    };
  }

  public static preProcess({ description, name, permissions }: INewRole | IUpdateRole): INewRole | IUpdateRole {
    return {
      description: description.trim(),
      name: name.trim(),
      permissions: [...new Set(permissions)],
    };
  }

  // https://stackoverflow.com/a/11040508
  public static isProperty(property: string): boolean {
    const a = RoleMapper.toRole({} as RoleDto);
    return !!a.hasOwnProperty(property);
  }
}
