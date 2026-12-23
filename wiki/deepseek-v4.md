# DeepSeek-V4: Towards Highly Efficient Million-Token Context Intelligence

> DeepSeek-AI 的 MoE 语言模型系列技术报告，以 CSA 与 HCA 混合注意力实现百万 token 原生上下文，并引入 mHC 与 Muon 优化器。

**DeepSeek-V4: Towards Highly Efficient Million-Token Context Intelligence** 是 DeepSeek-AI 发布的 DeepSeek-V4 系列预览版技术报告，介绍两款混合专家（Mixture-of-Experts，MoE）语言模型：DeepSeek-V4-Pro（1.6T 总参数、49B 激活参数）与 DeepSeek-V4-Flash（284B 总参数、13B 激活参数），两者均原生支持 100 万 token 的上下文长度[1]。本地收录的是 arXiv 预印本第 1 版，共 58 页 PDF[2]。

## 架构创新

报告指出，推理模型带来的测试时扩展（test-time scaling）受制于标准注意力机制的二次计算复杂度，这使超长上下文与长周期任务成为瓶颈[1]。DeepSeek-V4 在保留 DeepSeekMoE 框架与多 token 预测（Multi-Token Prediction，MTP）策略的同时，引入三项关键升级[1]：

- **混合注意力**：结合压缩稀疏注意力（Compressed Sparse Attention，CSA）与重度压缩注意力（Heavily Compressed Attention，HCA）。CSA 沿序列维度压缩 KV 缓存后执行 DeepSeek 稀疏注意力（DSA）；HCA 采用更激进的压缩但保留稠密注意力[1]。
- **流形约束超连接**（Manifold-Constrained Hyper-Connections，mHC）：改进常规残差连接，增强建模能力[1]。
- **Muon 优化器**：加快收敛并提高训练稳定性[1]。

在 100 万 token 上下文设置下，DeepSeek-V4-Pro 的单 token 推理 FLOPs 与 KV 缓存分别为 DeepSeek-V3.2 的 27% 与 10%；DeepSeek-V4-Flash 分别为 10% 与 7%[1]。路由专家参数采用 FP4 精度[1]。

## 训练与后训练

两款模型分别使用 32T 与 33T token 预训练，原生支持百万长度上下文[1]。后训练采用两阶段范式：先针对数学、代码、智能体、指令遵循等领域分别独立培养专家模型（监督微调加基于 GRPO 的强化学习），再以在策略蒸馏（on-policy distillation）把多个专家整合为单一模型[1]。后训练阶段还对 MoE 专家权重与 indexer QK 路径引入 FP4 量化感知训练[1]。

## 基础设施与评估

报告第 3 节介绍配套基础设施：MoE 模块计算、通信与访存完全重叠的单一融合核，TileLang 领域特定语言，批量不变且确定性的核库，带张量级检查点与混合 ZeRO 策略的训练框架，以及异构 KV 缓存与磁盘存储策略[1]。

评估部分覆盖知识、推理、代码与智能体任务；DeepSeek-V4-Pro-Max（最大推理强度模式）在开放模型中的知识基准上表现领先，推理性能接近前沿闭源模型，智能体能力具有竞争力[1]。第 5.4.4 节给出研发编码基准：DeepSeek-V4-Pro-Max 通过率为 67%，高于 Claude Sonnet 4.5 的 47%，接近 Claude Opus 4.5 的 70%[1]。作者也指出架构相对复杂、Anticipatory Routing 与 SwiGLU Clamping 的稳定性机理尚待深入研究，并计划探索稀疏嵌入、低延迟架构、长周期智能体与多模态能力[1]。

## 本地收录

本工作区把原 PDF 作为只读来源收录于 `sources/deepseek-v4/`：原件 58 页[2]，提取稿 `deepseek-v4.md` 由 OXR API 全文提取，正文保留 `<!-- page N -->` 页标记，插图下载到该文件夹的 `images/` 并以相对路径引用[3]。引用原文时宜按页标记对照 PDF。

## 参考

1. [论文提取稿（含逐页原文）][c-v4-md]
2. [原论文 PDF][c-v4-pdf]
3. [提取与校验说明][c-v4-extraction]

## 外部链接

- [arXiv:2606.19348（论文页面）][u-arxiv]

[c-v4-md]: ../sources/deepseek-v4/deepseek-v4.md
[c-v4-pdf]: ../sources/deepseek-v4/deepseek-v4.pdf
[c-v4-extraction]: ../sources/deepseek-v4/extraction.md

[u-arxiv]: https://arxiv.org/abs/2606.19348
