import { GroupRepository, UserRepository } from '@/data';
import { IRequestContext } from '@/types';

type Repositories = {
  group: GroupRepository;
  user: UserRepository;
};

export type IContext = {
  repositories: Repositories;
} & IRequestContext;
