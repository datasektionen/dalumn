import { GroupRepository } from '@/data';
import { IRequestContext } from '@/types';

type Repositories = {
  group: GroupRepository;
};

export type IContext = {
  repositories: Repositories;
} & IRequestContext;
