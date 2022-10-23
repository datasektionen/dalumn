import { INewGroup, IUpdateGroup, IUser, UserDto } from '@/types';
import { isObjectKey } from '@/utils';

export class UserMapper {
  public static toUserDto(user: IUser): UserDto {
    return {
      id: user.id,
      name: user.name,
      banned: user.banned,
      image: user.image,
      verified: user.verified,
      createdAt: user.createdAt,
      updatedAt: user.updatedAt,
      roleId: user.roleId,
    };
  }

  // Used by isProperty. Represents all valid keys of the entity
  private static newUser(): IUser {
    return {
      id: '',
      name: '',
      banned: false,
      email: '',
      googleId: '',
      image: '',
      createdAt: new Date(),
      updatedAt: new Date(),
      roleId: '',
      verified: false,
    };
  }

  public static preProcess({ bio, name }: INewGroup | IUpdateGroup): INewGroup | IUpdateGroup {
    return {
      bio: bio.trim(),
      name: name.trim(),
    };
  }

  // Used to validate orderBy keys
  public static isProperty(property: string): boolean {
    return isObjectKey<IUser>(property, UserMapper.newUser());
  }
}
