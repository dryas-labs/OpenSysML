# DRYAS 引擎变更

[English](CHANGES.md) | **简体中文**

本集成分支以 [Open-MBEE v0.14.1](https://github.com/Open-MBEE/OpenSysML/releases/tag/v0.14.1) 为基线，选择性迁移了 [DRYAS e06589ee2](https://github.com/dryas-labs/OpenSysML/commit/e06589ee2a4eaf1f7409960523a3d31d7c86ccef) 的改动。Systrace 已安装的引擎版本不受影响。

| 范围 | 行为 |
| --- | --- |
| 原生查询 | 三个实验性 stdio 接口保留原有的请求和响应格式。继承成员的结果标识存在歧义时，查询会明确报错。 |
| 补全 | 普通补全包含可见的导入名称、别名和短名称。注释中不提供代码补全。支持按需解析候选项文档。 |
| 模型大纲 | 文档符号展示声明类别、引用修饰符和显式类型，支持多类型和共轭类型。 |
| 类型检查 | 存在未解析名称时，继续报告能独立判定的显式类型和标量表达式错误。特征之间的结构性绑定检查等待名称解析完成。保留相互特化的特征类型，以及交叉特征从端点获得的隐含 Part 类型。 |
| 上游行为 | 沿用上游的导入优先级、元类可区分性规则、循环特化警告、隐含 Part 类型推导和声明自身文档查找。 |

详见[上游贡献和取舍](UPSTREAM.zh-Hans.md)及[构建与回归说明](docs/project/dryas-maintenance.md)。
