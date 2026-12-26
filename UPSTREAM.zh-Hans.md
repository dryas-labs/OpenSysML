# 上游贡献

[English](UPSTREAM.md) | **简体中文**

[PR #981](https://github.com/Open-MBEE/OpenSysML/pull/981) 已关闭，未直接合并。
本分支沿用上游的[导入隐藏实现](https://github.com/Open-MBEE/OpenSysML/pull/1062)和[元类可区分性规则](https://github.com/Open-MBEE/OpenSysML/pull/2853)。两个同名的 part 定义会相互隐藏，分别为 part 和 attribute 的两个同名定义则可以区分。

上游的[隐含 Part 类型](https://github.com/Open-MBEE/OpenSysML/pull/1484)、[循环特化警告](https://github.com/Open-MBEE/OpenSysML/pull/2865)和[声明自身文档查找](https://github.com/Open-MBEE/OpenSysML/pull/2128)均予以保留。
其余[下游改动](CHANGES.zh-Hans.md)独立维护。是否接纳贡献以及何时发布由 Open-MBEE 维护者决定。

## 下游 CI

DRYAS Engine CI 在集成分支或 main 收到推送和拉取请求时运行，也支持手动触发。
工作流在 Ubuntu 和 Windows 上编译并检查引擎，不发布版本。详见[本地检查说明](docs/project/dryas-maintenance.md)。

## 许可证与归属维护

保留 LICENSE、适用的版权与归属声明以及上游 NOTICE 内容。修改过的上游文件必须带有醒目的
修改声明，Git 提交或 SPDX 标识本身不能替代。文件内简述修改，面向使用者的变更另行记录。
添加 DRYAS 归属说明时保留原有声明，不将未改动的上游代码声称为 DRYAS 所有。

对没有注释的格式，应选择格式允许的声明方式并验证读取方。重新生成测试样本时保留精确比对。

新增维护文档提供英文和简体中文（zh-Hans）。法律文本保留原文，不将上游既有文档宣称为已完整翻译。
