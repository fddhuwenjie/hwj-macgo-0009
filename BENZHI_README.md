# 本质评测环境说明

## 项目

- 项目编号：`hwj-macgo-0009`
- 项目名称：数据集版本谱系核心
- 项目说明：数据集不可变版本与转换谱系的可恢复持久化核心库

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-macgo-0009:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-macgo-0009:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-macgo-0009:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 数据集版本谱系核心

这是一个单进程可嵌入的 Go 库，用于管理数据集版本谱系。它支持登记源片段、生成不可变快照、组合转换、撤销未发布结果和发布版本。转换只能读取已冻结输入，谱系保持无环，发布标签不可漂移，操作失败不留下孤立版本。

## 功能特性

- **源片段登记**：登记数据集源片段，标记元数据。
- **不可变快照**：从源片段生成快照，快照内容不可变，作为转换的输入。
- **组合转换**：多个快照组合成一个转换任务，输出转换结果。
- **发布标签**：为快照或转换结果打上不可变的发布标签。
- **撤销未发布结果**：撤销未发布的节点及其下游未发布节点，保持谱系一致性。
- **派生查询**：影响范围、祖先来源、拓扑次序稳定排序。
- **持久化与恢复**：使用追加日志（带版本、长度和校验）进行持久化，中断后可安全恢复、截断损坏尾部。
- **并发安全**：所有操作线程安全。

## 目录结构

```
.
├── model/           # 领域模型
├── lineage/         # 状态编排与业务规则
├── store/           # 持久化与恢复
├── query/           # 派生查询
├── docs/            # 设计文档
├── go.mod
└── README.md
```

## 快速开始

```go
import (
    "dataset-lineage/lineage"
    "dataset-lineage/store"
)

func main() {
    st, err := store.NewFileStore("lineage.log")
    if err != nil { panic(err) }
    svc, err := lineage.NewLineageService(st)
    if err != nil { panic(err) }

    // 登记源片段
    src, err := svc.RegisterSourceFragment("dataset1", []byte("raw data"), nil)
    // 生成快照
    snap, err := svc.CreateSnapshot(src.ID)
    // 组合转换
    result, err := svc.CreateTransformTask([]string{snap.ID}, lineage.TransformSpec{Command: "process"})
    // 发布
    _, err = svc.PublishVersion(result.ID, "v1.0")
}
```

## 测试

运行全部测试：
```
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

包含正常处理链、失败状态不变、重开恢复、历史隔离、稳定排序、并发访问和模糊测试。

## 设计文档

参见 [docs/design.md](docs/design.md)。
