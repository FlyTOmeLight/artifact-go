# Artifact Helm chart

本 chart 管理 Artifact/Storage 组合服务、TLS/S3 代理、PostgreSQL、Service 和公开配置。凭据只引用已有 Secret；`postgres.existingClaim` 非空时引用已有 PVC，否则创建带 `helm.sh/resource-policy: keep` 的 PVC。卸载 release 不删除外部 Secret 或既有 PVC。

当前 OrbStack 部署由 [Forge umbrella chart](../forge/README.md) 统一管理，安装、升级与配置以该入口为准。原独立部署环境已退役，其本机 values 已移除。此 chart 不单独创建 tenant、web、Casdoor 或 JuiceFS；完整安装及 IAM 初始化由 umbrella chart 编排。

配置变更通过 Pod template 中的 checksum 自动触发更新。外部 Secret 内容变更后需重启对应的 Artifact Deployment；当前部署的资源名与操作入口见 [Forge 部署说明](../../deploy/forge/README.md)。不使用 `--reuse-values` 隐藏环境配置。

API 和代理容器退出前各等待 10 秒，在 Service 端点移除传播期间继续接收残余流量；Pod 总退出期限为 45 秒。使用 kubelet 执行的 `preStop.sleep`，scratch 镜像不需要添加 shell。OrbStack Kubernetes 1.36 已实测支持。此窗口已通过本机重启回归，其他环境应根据实际转发传播时间验收；详见 [重启故障记录](../../docs/restart-network-20261017.md)。

默认 `probes.mode=http`。API 容器在 18080 端口使用 `/readyz` 检查 Artifact 与已配置的 Storage 数据库连接，使用 `/livez` 检查进程是否能响应。收到退出信号后，框架先让 `/readyz` 返回 503，再排空请求。旧镜像可通过 `probes.mode=tcp` 保留 TCP 就绪探针。

Forge 模式在代理终止 TLS，API 探针使用 HTTP。独立 Chart 的 `config.HTTPServer.TLS.Enable=true` 会将两个探针切换到 HTTPS。若 TLS 开关在应用启动时从环境变量解析，请在 values 中显式设置 `probes.scheme`（`HTTP` 或 `HTTPS`）。HTTPS 监听配置了 `ClientCAFile` 时，Chart 使用 TCP 就绪探针，因为 kubelet 的 HTTP 探针无法提交客户端证书。

已退役环境曾将六个 Deployment/Service/ConfigMap 从 kubectl 迁移到 Helm：先备份、对比配置，再使用一次 `--take-ownership --force-conflicts` 接管。当时的 `artifact-integration-db` PVC 保持外部所有权；这不是当前安装步骤。

TLS Secret 包含 `ca.crt`、`artifact.crt`、`artifact.key`。数据库 Secret 提供 PostgreSQL 环境变量，init Secret 提供初始化 SQL，仅在空数据目录建库。应用 Secret 包含配置中 `${env:...}` 引用的变量。Forge 部署将 `DB.AutoMigrate` 与 `StorageDB.AutoMigrate` 均设为 `true`，服务启动时通过 `service.New` 和 `service.NewStorage` 执行 GORM AutoMigrate，保留当前 schema 的外键约束。Artifact/Storage 不使用独立迁移命令或 migrate initContainer；`storage-iam` initContainer 继续负责 JuiceFS IAM 初始化。全新整套安装使用 [Forge umbrella chart](../forge/README.md)，由它生成凭据、证书和双库初始化配置。

文件查询、绑定和释放在进程内调用，不配置内部 HTTP、服务 token 或监听端口。`StorageConsumerID` 必须与已有 storage_references 的归属一致；升级时保留该部署的现有值。

Forge 模式通过 `forgeTenant.allowedPropagationServices` 配置可透传用户身份的服务名，默认空列表，拒绝服务透传。umbrella chart 对应路径为 `artifact.forgeTenant.allowedPropagationServices`。启用前须确认 Forge `/internal/v1/service/self` 返回的服务名；请求使用该服务自己的 Bearer 凭据，同时携带一致的 `x-forge-*` 与 `x-impersonate-target-*` 租户、用户和可选项目字段。服务负责先核验目标身份和范围，Artifact 仍要求 `X-Resource-User-ID` 与目标用户一致。普通用户会话和 API key 请求无需加入此名单。
