import { INewGroup, IUpdateGroup, IUser, UserDto } from '@/types';

export class UserMapper {
  // TODO: don't provide email, banned, verified if no access
  public static toUserDto(user: IUser): UserDto {
    return {
      id: user.id,
      name: user.name,
      banned: user.banned,
      email: user.email,
      image: user.image,
      verified: user.verified,
      createdAt: user.createdAt,
      updatedAt: user.updatedAt,
      roleId: user.roleId,
    };
  }

  public static toUser(userDto: UserDto): IUser {
    return {
      id: userDto.id,
      name: userDto.name,
      banned: userDto.banned,
      email: userDto.email,
      googleId: '',
      image: userDto.image,
      createdAt: userDto.createdAt,
      updatedAt: userDto.updatedAt,
      roleId: '',
      verified: userDto.verified,
    };
  }

  public static preProcess({ bio, name }: INewGroup | IUpdateGroup): INewGroup | IUpdateGroup {
    return {
      bio: bio.trim(),
      name: name.trim(),
    };
  }

  // https://stackoverflow.com/a/11040508
  public static isProperty(property: string): boolean {
    const a = UserMapper.toUser({} as UserDto);
    return !!a.hasOwnProperty(property);
  }
}
