# mysql-go

轻量级 `mysql` CLI 替代工具，面向容器环境（如 ECS Fargate）的查询与 CSV 导入导出场景。

## 模块划分

- `main.go`：参数解析、连接初始化、流程调度。
- `export_csv.go`：查询结果导出（CSV / 文本）。
- `import_csv.go`：控制文件驱动的 CSV 导入与 merge 执行。
- `mycnf.go`：`MYSQL_DEFAULTS_FILE` / `~/.my.cnf` 密码解析。

## 关键参数

- `-e "SQL"` / `-c "SQL"`：执行 SQL。
- `-f <file>`：从文件读取 SQL（`-` 表示 stdin）。
- `-t` / `-N`：仅输出数据行。
- `-export`：CSV 导出模式。
- `--output <file>`：输出到文件。
- `-import <control.toml>`：按控制文件执行 CSV 导入。

## import control.toml 约束

`mysql-go` 的 `-import` 与 `psql-go` 保持一致字段语义：

- `target_table`
- `staging_table_prefix`
- `merge_sql_file`
- `env_file`
- `copy_columns`

`copy_columns` 支持：

- `col`（按顺序映射）
- `col:10`（取 CSV 第 10 列，1-based）
- `col:fixed:value` / `col:value:fixed`（固定值）

## CSV 处理说明

- 导出使用 Go 标准库 `encoding/csv.Writer`。
- 导入使用 Go 标准库 `encoding/csv.Reader`，支持可变列宽。
- 导入首行会做 BOM 去除与表头自动识别。

## 构建

```bash
# Windows
build.bat

# PowerShell
.\build.ps1
```
