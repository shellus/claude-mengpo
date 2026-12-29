# 维护说明

入口为 claude_mengpo.py，兼容 Python 3.10+，保持单文件、只依赖标准库。运行 python3 claude_mengpo.py scan 预览，Windows 使用 python。

提交前执行 python3 -m unittest -v。测试只使用临时目录并模拟外部认证、桌面应用和服务，禁止操作开发者的登录状态。清理范围以 README.md 和 USAGE.md 为准。扩展范围时同步补充预览、保护路径与失败场景测试。

发布前更新 VERSION，运行 python3 release.py 生成 dist 下的脚本和 SHA256SUMS，使用对应的 vX.Y.Z 标签发布并检查远端摘要。
