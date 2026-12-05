package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type treeIndex map[string]string

var treeName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func storageClient() (*minio.Client, error) {
	endpoint := os.Getenv("WHISK_STORAGE_ENDPOINT")
	if endpoint == "" {
		return nil, nil
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	return minio.New(u.Host, &minio.Options{
		Creds:        credentials.NewStaticV4(os.Getenv("WHISK_STORAGE_ACCESS_KEY"), os.Getenv("WHISK_STORAGE_SECRET_KEY"), ""),
		Secure:       u.Scheme == "https",
		Region:       os.Getenv("WHISK_STORAGE_REGION"),
		BucketLookup: minio.BucketLookupPath,
	})
}

func validTreeFile(tree, file string) bool {
	return treeName.MatchString(tree) && file != "." && path.Clean(file) == file && filepath.IsLocal(filepath.FromSlash(file)) && !strings.HasPrefix(file, "..")
}

func treePath(dir, rel string) (string, error) {
	local := filepath.FromSlash(rel)
	if !filepath.IsLocal(local) {
		return "", fmt.Errorf("the tree index names %q, which is outside the tree", rel)
	}
	return filepath.Join(dir, local), nil
}

func treeKey(tree, rel string) string {
	return os.Getenv("WHISK_STORAGE_PREFIX") + "trees/" + tree + "/" + rel
}

func indexKey(tree string) string {
	return os.Getenv("WHISK_STORAGE_PREFIX") + "trees/" + tree + ".index.json"
}

func PullTree(ctx context.Context, c *minio.Client, tree, dir string) error {
	remote, err := readIndex(ctx, c, tree)
	if err != nil {
		return err
	}
	local, err := hashDir(dir)
	if err != nil {
		return err
	}
	for _, rel := range sortedKeys(remote) {
		if local[rel] == remote[rel] {
			continue
		}
		target, err := treePath(dir, rel)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		if err := c.FGetObject(ctx, os.Getenv("WHISK_STORAGE_BUCKET"), treeKey(tree, rel), target, minio.GetObjectOptions{}); err != nil {
			return err
		}
	}
	for rel := range local {
		if _, kept := remote[rel]; !kept {
			if err := os.Remove(filepath.Join(dir, filepath.FromSlash(rel))); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}

func PushTree(ctx context.Context, c *minio.Client, tree, dir string) error {
	remote, err := readIndex(ctx, c, tree)
	if err != nil {
		return err
	}
	local, err := hashDir(dir)
	if err != nil {
		return err
	}
	bucket := os.Getenv("WHISK_STORAGE_BUCKET")
	for _, rel := range sortedKeys(local) {
		if remote[rel] == local[rel] {
			continue
		}
		if _, err := c.FPutObject(ctx, bucket, treeKey(tree, rel), filepath.Join(dir, filepath.FromSlash(rel)), minio.PutObjectOptions{}); err != nil {
			return err
		}
	}
	body, err := json.Marshal(local)
	if err != nil {
		return err
	}
	if _, err := c.PutObject(ctx, bucket, indexKey(tree), bytes.NewReader(body), int64(len(body)), minio.PutObjectOptions{ContentType: "application/json"}); err != nil {
		return err
	}
	for rel := range remote {
		if _, kept := local[rel]; !kept {
			if err := c.RemoveObject(ctx, bucket, treeKey(tree, rel), minio.RemoveObjectOptions{}); err != nil {
				return err
			}
		}
	}
	return nil
}

func readIndex(ctx context.Context, c *minio.Client, tree string) (treeIndex, error) {
	obj, err := c.GetObject(ctx, os.Getenv("WHISK_STORAGE_BUCKET"), indexKey(tree), minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()
	body, err := io.ReadAll(obj)
	if minio.ToErrorResponse(err).Code == "NoSuchKey" {
		return treeIndex{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := treeIndex{}
	return out, json.Unmarshal(body, &out)
}

func hashDir(dir string) (treeIndex, error) {
	out := treeIndex{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && p == dir {
			return filepath.SkipDir
		}
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		sum, err := fileSHA256(p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = sum
		return nil
	})
	return out, err
}

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sortedKeys(m treeIndex) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
