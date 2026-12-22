# Attention Is All You Need

> Vaswani 等人 2017 年提出的 Transformer 架构论文，用自注意力替代循环与卷积，成为后续大规模语言模型的基础架构。

**Attention Is All You Need** 是 Ashish Vaswani、Noam Shazeer、Niki Parmar、Jakob Uszkoreit、Llion Jones、Aidan N. Gomez、Łukasz Kaiser 与 Illia Polosukhin 合著的论文，发表于第 31 届神经信息处理系统大会（NIPS 2017）[1]。论文提出 Transformer：一种完全基于注意力机制、不使用循环与卷积的序列转换架构，在机器翻译任务上以更低的训练成本取得了当时的最佳质量[1]。本地收录的是 arXiv 预印本第 7 版（2023 年 8 月 2 日），共 15 页 PDF[2]。

## 研究动机

此前的序列建模与转换主流是循环神经网络（含 LSTM、门控循环单元）与编码器—解码器架构，最佳模型还经由注意力机制连接编码器与解码器[1]。循环模型沿序列位置逐步计算隐藏状态，这种顺序性无法在训练样本内部并行，长序列下内存约束又限制了跨样本批处理；卷积类模型（Extended Neural GPU、ByteNet、ConvS2S）虽可并行，但关联任意两位置所需的操作数随距离增长[1]。论文提出以自注意力直接建立输入与输出间的全局依赖，把任意两位置的关联降至常数次操作，从而显著提高并行度[1]。

## 模型架构

Transformer 沿用编码器—解码器结构。编码器由 6 个相同层堆叠而成，每层含多头自注意力与逐位置全连接前馈网络两个子层，每个子层外有残差连接与层归一化，输出为 `LayerNorm(x + Sublayer(x))`；所有子层及嵌入层输出维度为 `dmodel = 512`[1]。解码器同样堆 6 层，另插入一个对编码器输出做多头注意力的第三子层，并通过掩码保证自回归生成时只能看到已生成的位置[1]。

核心是缩放点积注意力 `Attention(Q,K,V) = softmax(QKᵀ/√dk)V`；多头注意力把查询、键、值投影到多个子空间并行计算注意力再拼接，补偿单点平均带来的有效分辨率下降[1]。此外模型用逐位置前馈网络、学习到的位置嵌入与正弦位置编码引入序列顺序信息[1]。

## 实验与结果

论文在 WMT 2014 英德与英法机器翻译任务上评估。基础模型在 8 块 P100 GPU 上训练 10 万步、约 12 小时；大模型训练 3.5 天[1]。英德任务上大模型取得 28.4 BLEU，比此前包括集成模型在内的最佳结果高 2 BLEU 以上；英法任务上摘要报告 41.8 BLEU，正文第 6.1 节则记为 41.0 BLEU，两处数值不一致，引用时应注明出处[1]。训练成本以训练时间、GPU 数与单精度算力估算，论文称其低于同期竞争模型[1]。在英语成分句法分析任务上，Transformer 在大小两种训练数据设置下也取得较好结果，显示其可迁移性[1]。

论文第 6.2 节做了模型变体实验：改变注意力头数与键维度会影响质量，头数过多或过少都会下降；单头约为最佳设置的 0.9 BLEU 差[1]。第 3 节以每层复杂度、顺序操作数与最大路径长度三项指标，把自注意力与循环、卷积层作比较[1]。

## 本地收录

本工作区把原 PDF 作为只读来源收录于 `sources/attention-is-all-you-need/`：原件为 15 页 PDF[2]，提取稿 `attention-is-all-you-need.md` 由 OXR API 全文提取，正文保留 `<!-- page N -->` 页标记，5 张插图下载到该文件夹的 `images/` 并以相对路径引用[3]。引用原文时宜按页标记对照 PDF。

## 参考

1. [论文提取稿（含逐页原文）][c-attention-md]
2. [原论文 PDF][c-attention-pdf]
3. [提取与校验说明][c-attention-extraction]

## 外部链接

- [arXiv:1706.03762（论文页面）][u-arxiv]

[c-attention-md]: ../sources/attention-is-all-you-need/attention-is-all-you-need.md
[c-attention-pdf]: ../sources/attention-is-all-you-need/attention-is-all-you-need.pdf
[c-attention-extraction]: ../sources/attention-is-all-you-need/extraction.md

[u-arxiv]: https://arxiv.org/abs/1706.03762
