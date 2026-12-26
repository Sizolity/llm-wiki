# REST API Tutorial：设计指南（Guides）

> 原站「Guides」分类下的全部文章索引与主题概览，共 22 个入口。

原站「Guides」分类围绕 REST API 的横切设计议题展开，涵盖缓存、内容协商、HATEOAS、幂等性、无状态、版本化、分页排序与过滤、压缩、JWT 认证、安全要点与 OWASP API 安全风险、速率限制与限流、性能测试、健康检查、可扩展性、搜索、大载荷处理及安全响应头[1]。

该分类还收录 REST 与 GraphQL、gRPC 的对比，以及最佳实践与面试问答，适合在掌握基础约束后按主题查阅[1]。

本分类的侧边栏目录与提取说明分别见 [1]、[2]。

## 文章清单

下表按原站侧边栏顺序列出本分类的全部文章；编号与文末参考条目一一对应[1]。

| 原站文章 | 引用 |
| --- | --- |
| REST vs GraphQL vs gRPC | [3] |
| JWT Auth: Storage, Refresh and Expiration | [4] |
| Caching REST API Response | [5] |
| REST Resource Representation Compression | [6] |
| Content Negotiation in a REST API | [7] |
| HATEOAS Driven REST APIs | [8] |
| Idempotent REST API | [9] |
| REST API Security Essentials | [10] |
| REST API Versioning: How to Version a REST API? | [11] |
| Statelessness in REST API | [12] |
| REST API Response Pagination, Sorting and Filtering | [13] |
| REST API Performance Testing | [14] |
| Rate Limiting a REST API | [15] |
| REST API Scalability: How to Design APIs That Scale | [16] |
| Implementing Search in REST APIs: Design, Relevance, Examples | [17] |
| REST API Throttling: Algorithms, Headers and Examples | [18] |
| Large Payloads in REST APIs: Uploads, Downloads, Streaming | [19] |
| REST API Health Monitoring: Health Checks, Metrics, Alerts | [20] |
| Security Headers in REST APIs: What to Send and How to Test | [21] |
| OWASP API Security: Top 10 Risks in 2026 | [22] |
| REST API Best Practices | [23] |
| REST API Interview Questions and Answers | [24] |

## 本地收录

本分类的提取稿位于 `sources/restfulapi-net/guides/`，图片统一存于 `sources/restfulapi-net/images/`；提取方式、图片数量与已知留白见 [2]。文章在原站侧边栏中的位置与层级见 [1]。

## 相关页面

- [REST API Tutorial（restfulapi.net）文章合集][p-restfulapi-net]

## 参考

1. [站点目录：侧边栏分类与文章清单][c-site-index]
2. [提取与校验说明][c-extraction]
3. [REST vs GraphQL vs gRPC][c-rest-vs-graphql-vs-grpc]（Guides，原站 guides/rest-vs-graphql-vs-grpc.md）
4. [JWT Auth: Storage, Refresh and Expiration][c-jwt-auth-expiration-refresh-tokens]（Guides，原站 guides/jwt-auth-expiration-refresh-tokens.md）
5. [Caching REST API Response][c-caching]（Guides，原站 guides/caching.md）
6. [REST Resource Representation Compression][c-rest-resource-compression]（Guides，原站 guides/rest-resource-compression.md）
7. [Content Negotiation in a REST API][c-content-negotiation]（Guides，原站 guides/content-negotiation.md）
8. [HATEOAS Driven REST APIs][c-hateoas]（Guides，原站 guides/hateoas.md）
9. [Idempotent REST API][c-idempotent-rest-apis]（Guides，原站 guides/idempotent-rest-apis.md）
10. [REST API Security Essentials][c-security-essentials]（Guides，原站 guides/security-essentials.md）
11. [REST API Versioning: How to Version a REST API?][c-versioning]（Guides，原站 guides/versioning.md）
12. [Statelessness in REST API][c-statelessness]（Guides，原站 guides/statelessness.md）
13. [REST API Response Pagination, Sorting and Filtering][c-api-pagination-sorting-filtering]（Guides，原站 guides/api-pagination-sorting-filtering.md）
14. [REST API Performance Testing][c-rest-api-performance-testing]（Guides，原站 guides/rest-api-performance-testing.md）
15. [Rate Limiting a REST API][c-rest-api-rate-limit-guidelines]（Guides，原站 guides/rest-api-rate-limit-guidelines.md）
16. [REST API Scalability: How to Design APIs That Scale][c-designing-rest-apis-for-scalability]（Guides，原站 guides/designing-rest-apis-for-scalability.md）
17. [Implementing Search in REST APIs: Design, Relevance, Examples][c-implementing-search-in-rest-apis]（Guides，原站 guides/implementing-search-in-rest-apis.md）
18. [REST API Throttling: Algorithms, Headers and Examples][c-rest-api-throttling]（Guides，原站 guides/rest-api-throttling.md）
19. [Large Payloads in REST APIs: Uploads, Downloads, Streaming][c-handling-large-payloads-in-rest-apis]（Guides，原站 guides/handling-large-payloads-in-rest-apis.md）
20. [REST API Health Monitoring: Health Checks, Metrics, Alerts][c-rest-api-health-monitoring]（Guides，原站 guides/rest-api-health-monitoring.md）
21. [Security Headers in REST APIs: What to Send and How to Test][c-security-headers-in-rest-apis]（Guides，原站 guides/security-headers-in-rest-apis.md）
22. [OWASP API Security: Top 10 Risks in 2026][c-owasp-api-security-top-10-for-rest-apis]（Guides，原站 guides/owasp-api-security-top-10-for-rest-apis.md）
23. [REST API Best Practices][c-rest-api-best-practices]（Guides，原站 guides/rest-api-best-practices.md）
24. [REST API Interview Questions and Answers][c-rest-api-interview-questions]（Guides，原站 guides/rest-api-interview-questions.md）

[p-restfulapi-net]: ./restfulapi-net.md
[c-site-index]: ../sources/restfulapi-net/site-index.md
[c-extraction]: ../sources/restfulapi-net/extraction.md
[c-rest-vs-graphql-vs-grpc]: ../sources/restfulapi-net/guides/rest-vs-graphql-vs-grpc.md
[c-jwt-auth-expiration-refresh-tokens]: ../sources/restfulapi-net/guides/jwt-auth-expiration-refresh-tokens.md
[c-caching]: ../sources/restfulapi-net/guides/caching.md
[c-rest-resource-compression]: ../sources/restfulapi-net/guides/rest-resource-compression.md
[c-content-negotiation]: ../sources/restfulapi-net/guides/content-negotiation.md
[c-hateoas]: ../sources/restfulapi-net/guides/hateoas.md
[c-idempotent-rest-apis]: ../sources/restfulapi-net/guides/idempotent-rest-apis.md
[c-security-essentials]: ../sources/restfulapi-net/guides/security-essentials.md
[c-versioning]: ../sources/restfulapi-net/guides/versioning.md
[c-statelessness]: ../sources/restfulapi-net/guides/statelessness.md
[c-api-pagination-sorting-filtering]: ../sources/restfulapi-net/guides/api-pagination-sorting-filtering.md
[c-rest-api-performance-testing]: ../sources/restfulapi-net/guides/rest-api-performance-testing.md
[c-rest-api-rate-limit-guidelines]: ../sources/restfulapi-net/guides/rest-api-rate-limit-guidelines.md
[c-designing-rest-apis-for-scalability]: ../sources/restfulapi-net/guides/designing-rest-apis-for-scalability.md
[c-implementing-search-in-rest-apis]: ../sources/restfulapi-net/guides/implementing-search-in-rest-apis.md
[c-rest-api-throttling]: ../sources/restfulapi-net/guides/rest-api-throttling.md
[c-handling-large-payloads-in-rest-apis]: ../sources/restfulapi-net/guides/handling-large-payloads-in-rest-apis.md
[c-rest-api-health-monitoring]: ../sources/restfulapi-net/guides/rest-api-health-monitoring.md
[c-security-headers-in-rest-apis]: ../sources/restfulapi-net/guides/security-headers-in-rest-apis.md
[c-owasp-api-security-top-10-for-rest-apis]: ../sources/restfulapi-net/guides/owasp-api-security-top-10-for-rest-apis.md
[c-rest-api-best-practices]: ../sources/restfulapi-net/guides/rest-api-best-practices.md
[c-rest-api-interview-questions]: ../sources/restfulapi-net/guides/rest-api-interview-questions.md
