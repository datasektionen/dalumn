import { GroupDto, INewGroup, IUpdateGroup } from '@/types';
import { Group } from '@prisma/client';

export class GroupMapper {
  public static toGroupDto(group: Group): GroupDto {
    return {
      id: group.id,
      name: group.name,
      bio: group.bio,
      createdAt: group.createdAt,
      updatedAt: group.updatedAt,
    };
  }

  public static toGroup(groupDto: GroupDto): Group {
    return {
      id: groupDto.id,
      name: groupDto.name,
      bio: groupDto.bio,
      createdAt: groupDto.createdAt,
      updatedAt: groupDto.updatedAt,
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
    const a = GroupMapper.toGroup({} as GroupDto);
    return !!a.hasOwnProperty(property);
  }
}
