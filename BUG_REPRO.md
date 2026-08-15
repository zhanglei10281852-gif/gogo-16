# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA，再应用仓库内的可信测试补丁；不要在当前修复结果源码上期待重新出现修复前失败。

## 问题现象

删除文件后本地搜索仍返回它，请帮我修复。

首次 index 后删除目录中的文件，再对同一目录执行普通或 -force 增量索引，旧路径和唯一词仍留在索引中；文件内容更新能生效，但删除不能。同一个索引还可能包含其他根目录和名称前缀相似的目录，不能误删它们。

期望每次重扫只清除当前根目录中本次已不存在的文档及 posting，并保持其他根、相似前缀、更新和未变化文件正确。修复后保证 go test ./... 全绿。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-16
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-16.git
- parent SHA：d450cb92e874b6eb71a178c12da9e37618e36ae9

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-16.git bug-repro
cd bug-repro
git checkout --detach d450cb92e874b6eb71a178c12da9e37618e36ae9
git apply ../BENZHI_VALIDATION/trusted-test.patch
go test ./cmd/searchcli -run "^TestIndexRescan" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./cmd/searchcli -run "^TestIndexRescan" -count=1 -v
=== RUN   TestIndexRescanRemovesDeletedFileFromPersistedSearch
Scanning /tmp/TestIndexRescanRemovesDeletedFileFromPersistedSearch2456923118/002...
Found 2 candidate files
Added: 2, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanRemovesDeletedFileFromPersistedSearch2456923118/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanRemovesDeletedFileFromPersistedSearch2456923118/002...
Found 1 candidate files
Added: 0, Updated: 0, Unchanged: 1
Index saved to /tmp/TestIndexRescanRemovesDeletedFileFromPersistedSearch2456923118/001/.localsearch/index.gob
    index_lifecycle_test.go:30: expected one document after rescan, got 2
--- FAIL: TestIndexRescanRemovesDeletedFileFromPersistedSearch (0.00s)
=== RUN   TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot
Scanning /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3306526833/002/notes...
Found 1 candidate files
Added: 1, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3306526833/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3306526833/002/other...
Found 1 candidate files
Added: 1, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3306526833/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3306526833/002/notes-backup...
Found 1 candidate files
Added: 1, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3306526833/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3306526833/002/notes...
Found 0 candidate files
Added: 0, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3306526833/001/.localsearch/index.gob
    index_lifecycle_test.go:61: expected only the deleted root document to be removed, got 3 documents
--- FAIL: TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot (0.00s)
=== RUN   TestIndexRescanReconcilesDeletesWithForceAndUpdates
=== RUN   TestIndexRescanReconcilesDeletesWithForceAndUpdates/incremental
Scanning /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesincremental610296632/002...
Found 2 candidate files
Added: 2, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesincremental610296632/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesincremental610296632/002...
Found 1 candidate files
Added: 0, Updated: 1, Unchanged: 0
Index saved to /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesincremental610296632/001/.localsearch/index.gob
    index_lifecycle_test.go:93: expected one document after update and deletion, got 2
=== RUN   TestIndexRescanReconcilesDeletesWithForceAndUpdates/force
Scanning /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesforce1617406345/002...
Found 2 candidate files
Added: 2, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesforce1617406345/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesforce1617406345/002...
Found 1 candidate files
Added: 0, Updated: 1, Unchanged: 0
Index saved to /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesforce1617406345/001/.localsearch/index.gob
    index_lifecycle_test.go:93: expected one document after update and deletion, got 2
--- FAIL: TestIndexRescanReconcilesDeletesWithForceAndUpdates (0.01s)
    --- FAIL: TestIndexRescanReconcilesDeletesWithForceAndUpdates/incremental (0.00s)
    --- FAIL: TestIndexRescanReconcilesDeletesWithForceAndUpdates/force (0.00s)
FAIL
FAIL	github.com/localsearch/cli/cmd/searchcli	0.016s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./cmd/searchcli -run "^TestIndexRescan" -count=1 -v
=== RUN   TestIndexRescanRemovesDeletedFileFromPersistedSearch
Scanning /tmp/TestIndexRescanRemovesDeletedFileFromPersistedSearch1435502877/002...
Found 2 candidate files
Added: 2, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanRemovesDeletedFileFromPersistedSearch1435502877/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanRemovesDeletedFileFromPersistedSearch1435502877/002...
Found 1 candidate files
Added: 0, Updated: 0, Unchanged: 1
Index saved to /tmp/TestIndexRescanRemovesDeletedFileFromPersistedSearch1435502877/001/.localsearch/index.gob
    index_lifecycle_test.go:30: expected one document after rescan, got 2
--- FAIL: TestIndexRescanRemovesDeletedFileFromPersistedSearch (0.06s)
=== RUN   TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot
Scanning /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3960884154/002/notes...
Found 1 candidate files
Added: 1, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3960884154/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3960884154/002/other...
Found 1 candidate files
Added: 1, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3960884154/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3960884154/002/notes-backup...
Found 1 candidate files
Added: 1, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3960884154/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3960884154/002/notes...
Found 0 candidate files
Added: 0, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot3960884154/001/.localsearch/index.gob
    index_lifecycle_test.go:61: expected only the deleted root document to be removed, got 3 documents
--- FAIL: TestIndexRescanDoesNotDeleteOtherOrSimilarPrefixRoot (0.01s)
=== RUN   TestIndexRescanReconcilesDeletesWithForceAndUpdates
=== RUN   TestIndexRescanReconcilesDeletesWithForceAndUpdates/incremental
Scanning /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesincremental1027572608/002...
Found 2 candidate files
Added: 2, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesincremental1027572608/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesincremental1027572608/002...
Found 1 candidate files
Added: 0, Updated: 1, Unchanged: 0
Index saved to /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesincremental1027572608/001/.localsearch/index.gob
    index_lifecycle_test.go:93: expected one document after update and deletion, got 2
=== RUN   TestIndexRescanReconcilesDeletesWithForceAndUpdates/force
Scanning /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesforce3678547890/002...
Found 2 candidate files
Added: 2, Updated: 0, Unchanged: 0
Index saved to /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesforce3678547890/001/.localsearch/index.gob
Scanning /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesforce3678547890/002...
Found 1 candidate files
Added: 0, Updated: 1, Unchanged: 0
Index saved to /tmp/TestIndexRescanReconcilesDeletesWithForceAndUpdatesforce3678547890/001/.localsearch/index.gob
    index_lifecycle_test.go:93: expected one document after update and deletion, got 2
--- FAIL: TestIndexRescanReconcilesDeletesWithForceAndUpdates (0.02s)
    --- FAIL: TestIndexRescanReconcilesDeletesWithForceAndUpdates/incremental (0.01s)
    --- FAIL: TestIndexRescanReconcilesDeletesWithForceAndUpdates/force (0.01s)
FAIL
FAIL	github.com/localsearch/cli/cmd/searchcli	0.236s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

删除后 Document/posting/search 均清除；其他根和相似前缀不受影响；增量/force/更新回归通过；双架构定向、全量、build、vet 通过。
