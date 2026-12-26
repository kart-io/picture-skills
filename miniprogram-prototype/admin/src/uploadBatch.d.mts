export function uploadBatch<T>(
  files: Iterable<T>,
  upload: (file: T) => Promise<unknown>,
): Promise<Array<{ file: T; ok: true } | { file: T; ok: false; error: unknown }>>
