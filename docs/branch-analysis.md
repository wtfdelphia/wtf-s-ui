# 分支与远程仓库关系分析

> 分析对象:`wtf-s-ui` 后端仓库 + `wtf-s-ui-frontend` 前端仓库
> 生成时间:2026-12-23(v1.6.12 合并后刷新版;规则以 docs/合并上游与发布规则.md 为准)

## 一、远程仓库一览(后端 `wtf-s-ui`)

| 远程名 | 仓库地址 | 角色 |
|--------|----------|------|
| `up` | `git@github.com:Teminuosi/s-ui.git` | 定制化上游(定制线来源,qs 系列) |
| `cloud` | `git@github.com:alireza0/s-ui.git` | 原始上游项目(官方主线) |
| `down` | `git@github.com:wtfdelphia/wtf-s-ui.git` | 本仓库下游(定制成果发布目标) |

前端仓库 `wtf-s-ui-frontend` 同样配置 `cloud`/`up`/`down` 三远程
(分别指向 `alireza0/s-ui-frontend`、`Teminuosi/s-ui-frontend`、
`wtfdelphia/wtf-s-ui-frontend`),结构与后端完全同构。

## 二、分支关系图(当前状态)

```
后端:
 7cfb1a7 "simpler chart #1134"            ← 分叉点 (v1.4.2 + 1, 2026-06-23)
   │
   ├─ 官方线 +318 ──► 48eb34c v1.6.12 ──► down/main = v1.6.12 + shim 提交
   │                                      │   (install.sh/s-ui.sh 转发 latest release)
   │                                      └─ dev-custom = c1a9081
   │                                          (v1.6.3-qs2 线 merge v1.6.12,PR 合并提交)
   │
   ├─ 定制线 +78 ──► dbc700e ─────────────► up/main
   │
   └─ dev-patch = 7cfb1a7 + patch/ + docs/ ──► 已推 down
       (旧补丁集留痕标签 dev-patch-20261223)

前端:
 a4b8816 v1.4.2                             ← 分叉点 (2026-05-19)
   │
   ├─ 官方线 +115 ──► 5dd8081 v1.6.12 ────► down/main 快进目标(不加 shim)
   │                                      └─ dev-custom = fdf4de6
   │                                          (merge 官方 pin,PR 合并提交)
   │
   ├─ 定制线 +48 ──► 6b336cf ─────────────► up/main
   │
   └─ dev-patch = a4b8816 + patch/ ───────► 已推 down
       (旧补丁集留痕标签 dev-patch-20261223)

子模块锁定: 后端 dev-custom 的 frontend gitlink = fdf4de6 (前端 dev-custom)
```

## 三、分支指向明细(实测,2026-12-23)

| 引用 | 提交 | 说明 |
|------|------|------|
| 后端 `dev-custom` | `c1a9081` | v1.6.3-qs2 线 merge 官方 v1.6.12 的 PR 合并提交 |
| 后端 `dev-patch` | 见 METADATA | 父提交 = `7cfb1a7`,仅多出 `patch/` 与 `docs/` |
| 后端 `main`(down) | `fc89af2` | 官方 v1.6.3 `13abbdc` + 一个 shim 提交(待同步 v1.6.12) |
| 官方 v1.6.12(后端) | `48eb34c` | 合并目标 tag;官方 tag 不推到 down |
| `up/main`(后端) | `dbc700e` | 定制线最新(qs49 后 install.sh 同机共存) |
| 前端 `dev-custom` | `fdf4de6` | merge 官方 pin `5dd8081` 的 PR 合并提交 |
| 前端 `dev-patch` | 见 METADATA | 父提交 = `a4b8816`,仅多出 `patch/` |
| 前端 `main`(down) | `f859e16` | 官方前端 v1.6.3(待快进 v1.6.12 pin) |
| `up/main`(前端) | `6b336cf` | 定制线最新 |

## 四、三条产品线的定位

| 线 | 内容 | 用途 |
|----|------|------|
| `main`(down) | 后端 = 官方目标 tag + 一个 shim 提交;前端 = 官方目标 tag | 官方存档、diff 基底、存量脚本入口转发(后端) |
| `dev-custom`(down) | 官方最新 release + 全部定制(merge 推进) | **实际产品分支**;补丁导出源 |
| `dev-patch`(down) | 分叉点 + `patch/`(后端另 `docs/`) | 补丁分发/存档,不参与开发 |

## 五、补丁管道(2026-12-23 刷新)

`dev-patch:patch/` 目录内容(后端):

| 文件 | 内容 | 校验结果 |
|------|------|----------|
| `01-up-main.patch` | `7cfb1a7 → up/main dbc700e`(约 224 KB) | ✓ 打回基底复现 up 树 |
| `02-cloud-main.patch` | `7cfb1a7 → v1.6.12 48eb34c`(约 1.9 MB) | ✓ 打回基底复现 v1.6.12 树 |
| `03-up-on-cloud.patch` | `v1.6.12 → dev-custom c1a9081`(约 112 KB) | ✓ 打在 v1.6.12 上复现 dev-custom 树 |
| `METADATA.json` | 全部 SHA 固定,`cloud_ref` 写目标 tag 名 | ✓ 与树一致 |
| `apply.sh` | 端到端应用脚本(打补丁→拉子模块→构建前端→构建后端) | ✓ 冒烟 |
| `verify.sh` | 7 项自动校验 | ✓ ALL CHECKS PASSED |

前端同构:01 约 212 KB、02 约 1.77 MB、03 约 106 KB。

## 六、复核命令

```bash
# dev-patch 语义校验:除 patch/、docs/ 外与分叉点无差异
git diff 7cfb1a7 dev-patch -- . ':!patch' ':!docs'    # 期望无输出

# 补丁全集校验(在仓库根目录)
bash patch/verify.sh                                  # 期望 ALL CHECKS PASSED
```

## 七、维护要点

1. 合并上游只合已发布 release,前端先行、后端跟进,`dev-custom` 以
   merge 推进、PR 只用 merge commit 合入(详见合并上游与发布规则)。
2. 每次合并后刷新补丁集:打 `dev-patch-YYYYMMDD` 留痕标签 → 重导
   02/03(01 仅 up 线有新提交时)→ 刷新 METADATA → verify/apply →
   amend `dev-patch` 单提交并 force-with-lease。
3. `up` 出新提交:只移植增量到 `dev-custom`(勿整份重放 01)。
