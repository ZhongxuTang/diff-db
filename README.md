# diff-db

`diff-db` 是一个用于对比 MySQL 数据库结构差异的小工具。

当前主要对比内容：

- 两个数据库之间缺失的表
- 公共表中的字段缺失情况
- 公共字段的 `type`、`null`、`key`、`default`、`extra` 差异

工具会从 Spring Boot YAML 配置文件中读取数据库连接信息，连接数据库后输出结构差异。

## 构建方法

本项目使用 Go 构建。

```bash
go build -o diff-db .
```

构建完成后，当前目录会生成 `diff-db` 可执行文件。

## 使用方法

传入两个需要对比的配置文件路径：

```bash
./diff-db /path/to/source-application.yaml /path/to/target-application.yaml
```

配置文件中需要包含以下 MySQL 配置：

```yaml
spring:
  datasource:
    dynamic:
      datasource:
        master:
          url: jdbc:mysql://127.0.0.1:3306/database_name
          username: root
          password: password
```

也可以一次传入多组配置文件，程序会按传入顺序两两对比：

```bash
./diff-db db-a.yaml db-b.yaml db-c.yaml db-d.yaml
```

上面的命令会对比：

- `db-a.yaml` 和 `db-b.yaml`
- `db-c.yaml` 和 `db-d.yaml`
