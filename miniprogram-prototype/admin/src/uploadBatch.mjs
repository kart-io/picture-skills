export async function uploadBatch(files, upload) {
  const results = []
  for (const file of files) {
    try {
      await upload(file)
      results.push({ file, ok: true })
    } catch (error) {
      results.push({ file, ok: false, error })
    }
  }
  return results
}
