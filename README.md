# Miyoushe-Task (_No longer maintained_)

![golang](https://img.shields.io/github/actions/workflow/status/starudream/miyoushe-task/golang.yml?style=for-the-badge&logo=github&label=golang)
![release](https://img.shields.io/github/v/release/starudream/miyoushe-task?style=for-the-badge)
![license](https://img.shields.io/github/license/starudream/miyoushe-task?style=for-the-badge)

## Config

- `global` [doc](https://github.com/starudream/go-lib/blob/v2/README.md) - [example](https://github.com/starudream/go-lib/blob/v2/app.example.yaml)

以下参数无需手动增加，可通过下方 [Account](#account) 初始化并扫码登录自动获取

```yaml
accounts:
  - phone: "手机号码，仅用作唯一标识，暂无实际作用"
    device:
      id: "设备标识，uuid，登录后建议不要修改"
      type: "手机类型，默认 2 为安卓"
      name: "手机型号，默认 Xiaomi 22011211C"
      model: "手机型号，默认 22011211C"
      version: "手机安卓版本，默认 13"
      channel: "渠道，默认 miyousheluodi"
    uid: "米游社 uid"
    gtoken: "game token，废弃"
    ctoken: "cookie token"
    mid: "米哈游 uid"
    stoken: "stoken v2"
    sign_game_ids: [ "游戏签到的游戏 id 列表，为空时签到所有游戏角色" ]

cron:
  spec: "签到奖励执行时间，默认 5 4 8 * * * 即每天 08:04:05"
  startup: "是否启动时执行一次，默认 false"

# 打码平台配置
rrocr:
    key: "from rrocr.com"
ttocr:
    key: "from ttocr.com"
    interval: 3s
    timeout: 90s
    item_id: 388
```


**账号凭据说明：** 游戏签到刷新 CookieToken 使用米哈游通行证 V2 换票接口。账号需要 `v2_` 开头的 `stoken` 和 `mid`；如果缺少其中任一项，请重新登录更新账号凭据。旧版 `getCookieAccountInfoBySToken` 接口已停用。

**验证码说明：** 触发 GeeTest 验证时，至少配置 `ttocr.key` 或 `rrocr.key`。两项均未配置时，任务会立即报告配置错误并停止验证码重试。

## Usage

```
> miyoushe-task -h
Usage:
  miyoushe-task [command]

Available Commands:
  account     Manage accounts
  config      Manage config
  cron        Run as cron job
  notify      Manage notify
  sign        Run sign task

Flags:
  -c, --config string   path to config file
  -h, --help            help for miyoushe-task
  -v, --version         version for miyoushe-task

Use "miyoushe-task [command] --help" for more information about a command.
```

### Account

```shell
# list accounts
miyoushe-task account list
# init account device information
miyoushe-task account init <account phone>
# login account by send phone code to get token
miyoushe-task account login <account phone>
```

如果登录时出现验证码， 下载项目中 [geetest.html](./geetest.html) 文件，本地打开文件后输入 `gt` 和 `challenge`，复制极验结果。

```text
aigis gt: abc, challenge: xyz
please enter GeeTest json string: {"geetest_challenge":"123","geetest_validate":"456","geetest_seccode":"789|jordan"}
```

![geetest](./docs/geetest1.png)

### SignForum `米游社每日任务`

```shell
miyoushe-task sign forum <account phone>
```

### SignGame `米游社游戏签到`

```shell
miyoushe-task sign game <account phone>
```

### Cron

```shell
miyoushe-task cron
```

### Service

```shell
# register as system service
miyoushe-task service --user --config miyoushe-task.yaml install
miyoushe-task service start
miyoushe-task service status
```

## Docker

```shell
mkdir miyoushe && touch miyoushe/app.yaml
docker run -it --rm -v $(pwd)/miyoushe:/miyoushe -e DEBUG=true starudream/miyoushe-task /miyoushe-task -c /miyoushe/app.yaml account init <account phone>
docker run -it --rm -v $(pwd)/miyoushe:/miyoushe -e DEBUG=true starudream/miyoushe-task /miyoushe-task -c /miyoushe/app.yaml account login <account phone>
docker run -it --rm -v $(pwd)/miyoushe:/miyoushe -e DEBUG=true starudream/miyoushe-task /miyoushe-task -c /miyoushe/app.yaml sign game <account phone>
```

## Docker Compose

```yaml
version: "3"
services:
  miyoushe:
    image: starudream/miyoushe-task
    container_name: miyoushe
    restart: always
    command: /miyoushe-task -c /miyoushe/app.yaml cron
    volumes:
      - "./miyoushe/:/miyoushe"
    environment:
      DEBUG: "true"
      app.log.console.level: "info"
      app.log.file.enabled: "true"
      app.log.file.level: "debug"
      app.log.file.filename: "/miyoushe/app.log"
      app.cron.spec: "5 4 8 * * *"
      app.rrocr.key: "foo"
```

## Thanks

- [mihoyo-api-collect](https://github.com/UIGF-org/mihoyo-api-collect)
- [miyoushe 2.62.2 salt](https://blog.starudream.cn/2023/11/09/miyoushe-salt-2.62.2/)

## [License](./LICENSE)
