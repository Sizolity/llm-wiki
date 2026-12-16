# 标题

Markdown Extra

# 目录

- 概述
- 主要扩展
  - 表格
  - 代码
- 引述
- 常见实现
- 示意
- 引用关系

# 内容

## 概述

行内元素可直接使用：*斜体*、**粗体**、`行内代码`；链接见 [CommonMark 官网](https://commonmark.org) 与 [[Markdown](./markdown.md)]。

## 主要扩展

1. 表格
2. 脚注
3. 定义列表
4. 围栏代码块

- 无序项：支持嵌套
  - 二级项
  - 二级项
- 另一项

### 表格

| 能力   | 普通 Markdown | Markdown Extra |
| ---- | ----------- | -------------- |
| 表格   | 不支持         | 支持             |
| 脚注   | 不支持         | 支持             |
| 围栏代码 | 部分支持        | 支持             |

### 代码

```go
func render(blocks []Block) string {
    var out strings.Builder
    for _, b := range blocks {
        out.WriteString(b.HTML())
    }
    return out.String()
}
```

## 引述

> 标记语言的价值不在于语法有多少，  
> 而在于写的人能否忘记语法。

---

## 常见实现

- Drupal
- TYPO3
- GitLab

## 示意

行内图片：

![Markdown Extra 标识](ds.icon)

引用式图片：

![标识](./ds.icon)

## 引用关系

行内链接：[CommonMark 官网](https://commonmark.org)

维基链接：[[Markdown](./markdown.md)]

引用式链接：[常见实现](./markdown-extra.md#常见实现)

Page 嵌入：正文出现 [Markdown](./markdown.md)，解析器按具名定义把目标内容嵌入。

下标引用：正文出现 [1](docs/llm-wiki-core-module-design.md#1-这个模块是什么)，解析器按数字定义解析为来源引用；同一来源可用 [2](raw/markdown-extra.md) 再次引用。

# 引用

1. LLM Wiki 核心模块设计
2. Markdown Extra 原始说明
