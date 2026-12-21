"""OXR-1.0 的本地 transformers 加载封装。

直接复用模型仓库里的 configuration_oxr.py / modeling_oxr.py（未改动），
避开 transformers 5.x 动态模块（trust_remote_code）对 config / modeling 分开缓存
导致的 AutoModel 注册类不一致问题；导入本包即完成 Siglip2NavitConfig 等注册。
"""
from .configuration_oxr import OXRConfig, Siglip2NavitConfig  # noqa: F401
from .modeling_oxr import OXR, Siglip2NavitModel  # noqa: F401
