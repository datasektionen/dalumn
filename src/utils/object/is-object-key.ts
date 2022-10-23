// https://stackoverflow.com/a/58962072/16911837
export function isObjectKey<T>(key: PropertyKey, obj: T): key is keyof T {
  return key in obj;
}
