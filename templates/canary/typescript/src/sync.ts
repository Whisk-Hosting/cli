import { DeleteObjectCommand, GetObjectCommand, NoSuchKey, PutObjectCommand, S3Client } from "@aws-sdk/client-s3";
import { createHash } from "node:crypto";
import { mkdir, mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, normalize, relative, sep } from "node:path";

type TreeIndex = Record<string, string>;

export const storageClient = (): S3Client | undefined => {
  const endpoint = process.env.WHISK_STORAGE_ENDPOINT;
  if (!endpoint) return undefined;
  return new S3Client({
    endpoint,
    region: process.env.WHISK_STORAGE_REGION || "us-east-1",
    forcePathStyle: true,
    credentials: { accessKeyId: process.env.WHISK_STORAGE_ACCESS_KEY ?? "", secretAccessKey: process.env.WHISK_STORAGE_SECRET_KEY ?? "" },
  });
};

const bucket = () => process.env.WHISK_STORAGE_BUCKET ?? "";
const treeKey = (tree: string, rel: string) => `${process.env.WHISK_STORAGE_PREFIX ?? ""}trees/${tree}/${rel}`;
const indexKey = (tree: string) => `${process.env.WHISK_STORAGE_PREFIX ?? ""}trees/${tree}.index.json`;

const sha256 = (body: Uint8Array) => createHash("sha256").update(body).digest("hex");

export const hashDir = async (dir: string): Promise<TreeIndex> => {
  const out: TreeIndex = {};
  let entries;
  try {
    entries = await readdir(dir, { recursive: true, withFileTypes: true });
  } catch (err) {
    if ((err as NodeJS.ErrnoException).code === "ENOENT") return out;
    throw err;
  }
  for (const e of entries) {
    if (!e.isFile()) continue;
    const full = join(e.parentPath, e.name);
    out[relative(dir, full).split(sep).join("/")] = sha256(await readFile(full));
  }
  return out;
};

const readIndex = async (c: S3Client, tree: string): Promise<TreeIndex> => {
  try {
    const res = await c.send(new GetObjectCommand({ Bucket: bucket(), Key: indexKey(tree) }));
    return JSON.parse(await res.Body!.transformToString()) as TreeIndex;
  } catch (err) {
    if (err instanceof NoSuchKey) return {};
    throw err;
  }
};

export const pullTree = async (c: S3Client, tree: string, dir: string): Promise<void> => {
  const [remote, local] = await Promise.all([readIndex(c, tree), hashDir(dir)]);
  for (const rel of Object.keys(remote).sort()) {
    if (local[rel] === remote[rel]) continue;
    const res = await c.send(new GetObjectCommand({ Bucket: bucket(), Key: treeKey(tree, rel) }));
    const target = join(dir, ...rel.split("/"));
    await mkdir(dirname(target), { recursive: true, mode: 0o700 });
    await writeFile(target, await res.Body!.transformToByteArray(), { mode: 0o600 });
  }
  for (const rel of Object.keys(local)) {
    if (!(rel in remote)) await rm(join(dir, ...rel.split("/")), { force: true });
  }
};

export const pushTree = async (c: S3Client, tree: string, dir: string): Promise<void> => {
  const [remote, local] = await Promise.all([readIndex(c, tree), hashDir(dir)]);
  for (const rel of Object.keys(local).sort()) {
    if (remote[rel] === local[rel]) continue;
    const body = await readFile(join(dir, ...rel.split("/")));
    await c.send(new PutObjectCommand({ Bucket: bucket(), Key: treeKey(tree, rel), Body: body }));
  }
  await c.send(new PutObjectCommand({ Bucket: bucket(), Key: indexKey(tree), Body: JSON.stringify(local), ContentType: "application/json" }));
  for (const rel of Object.keys(remote)) {
    if (!(rel in local)) await c.send(new DeleteObjectCommand({ Bucket: bucket(), Key: treeKey(tree, rel) }));
  }
};

export type SyncResult = { configured: boolean; tree?: string; file?: string; files?: number; value?: string | null; error?: string };

export const diagSync = async (tree: string, file: string, value?: string): Promise<[200 | 400 | 500, SyncResult]> => {
  const c = storageClient();
  if (!c) return [200, { configured: false }];
  if (!/^[a-z0-9][a-z0-9-]{0,63}$/.test(tree) || normalize(file) !== file || file.startsWith("/") || file.startsWith("..")) {
    return [400, { configured: true, error: "tree is lower case letters, digits and dashes; file is a relative path" }];
  }
  const work = await mkdtemp(join(tmpdir(), "sync-"));
  const fresh = await mkdtemp(join(tmpdir(), "sync-"));
  try {
    await pullTree(c, tree, work);
    if (value) {
      const target = join(work, ...file.split("/"));
      await mkdir(dirname(target), { recursive: true, mode: 0o700 });
      await writeFile(target, value, { mode: 0o600 });
      await pushTree(c, tree, work);
    }
    await pullTree(c, tree, fresh);
    const files = Object.keys(await hashDir(fresh)).length;
    let read: string | null = null;
    try {
      read = await readFile(join(fresh, ...file.split("/")), "utf8");
    } catch (err) {
      if ((err as NodeJS.ErrnoException).code !== "ENOENT") throw err;
    }
    return [200, { configured: true, tree, file, files, value: read }];
  } catch (err) {
    return [500, { configured: true, error: err instanceof Error ? err.message : String(err) }];
  } finally {
    await Promise.all([rm(work, { recursive: true, force: true }), rm(fresh, { recursive: true, force: true })]);
  }
};
