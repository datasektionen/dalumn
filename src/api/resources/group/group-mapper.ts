import { GroupDto, IGroup, INewGroup, IUpdateGroup } from '@/types';

export class GroupMapper {
  public static toGroupDto(group: IGroup): GroupDto {
    return {
      id: group.id,
      name: group.name,
      bio: group.bio,
      createdAt: group.createdAt,
      updatedAt: group.updatedAt,
    };
  }

  public static toGroup(groupDto: GroupDto): IGroup {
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
