#!/usr/bin/env python3
"""Minecraft 登录 + Mojang 公共接口 最小 demo（纯 Python 标准库，零依赖）

Mojang API 不需要任何密钥；下面第一条命令就是裸 GET 证明。

用法：
    python3 mc_auth_demo.py check [名字]     # 无密钥访问 Mojang API
    python3 mc_auth_demo.py login            # 设备码登录，走完整账号链路
    python3 mc_auth_demo.py refresh          # 用保存的 refresh_token 重新登录
"""

import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

# 官方 Minecraft 启动器的公开 client id。它「不是密钥」，不需要 client_secret。
CLIENT_ID = "00000000402b5328"
SCOPE = "XboxLive.signin offline_access"
AUTH = "https://login.microsoftonline.com/consumers/oauth2/v2.0"
STORE = os.path.join(os.path.dirname(os.path.abspath(__file__)), "mc_auth.json")


def request(url, *, method="GET", data=None, headers=None):
    """发请求并返回解析后的 JSON；错误响应也原样返回，交给调用方判断。"""
    if isinstance(data, dict):
        body = json.dumps(data).encode()
        headers = {
            "Content-Type": "application/json",
            "Accept": "application/json",
            **(headers or {}),
        }
    elif data is not None:
        body = urllib.parse.urlencode(data).encode()
        headers = {"Content-Type": "application/x-www-form-urlencoded", **(headers or {})}
    else:
        body = None

    req = urllib.request.Request(url, data=body, headers=headers or {}, method=method)
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            raw = resp.read().decode()
    except urllib.error.HTTPError as exc:
        raw = exc.read().decode()
    try:
        return json.loads(raw)
    except json.JSONDecodeError:
        return raw


def check(name="Notch"):
    """Mojang API：完全公开，无鉴权、无密钥。"""
    profile = request(f"https://api.mojang.com/users/profiles/minecraft/{name}")
    if not isinstance(profile, dict) or "id" not in profile:
        raise RuntimeError(f"没查到玩家 {name}: {profile}")
    uuid = profile["id"]
    textures = request(f"https://sessionserver.mojang.com/session/minecraft/profile/{uuid}")
    print(json.dumps({"name_to_uuid": profile, "uuid_to_profile": textures}, ensure_ascii=False, indent=2))


def device_code():
    return request(
        f"{AUTH}/devicecode",
        method="POST",
        data={"client_id": CLIENT_ID, "scope": SCOPE},
    )


def poll_token(device, interval=5):
    while True:
        result = request(
            f"{AUTH}/token",
            method="POST",
            data={
                "grant_type": "urn:ietf:params:oauth:grant-type:device_code",
                "client_id": CLIENT_ID,
                "device_code": device["device_code"],
            },
        )
        if "access_token" in result:
            return result
        error = result.get("error")
        if error == "authorization_pending":
            time.sleep(interval)
            continue
        if error == "slow_down":
            interval += 5
            time.sleep(interval)
            continue
        raise RuntimeError(f"登录失败: {result}")


def refresh_token(token):
    return request(
        f"{AUTH}/token",
        method="POST",
        data={
            "grant_type": "refresh_token",
            "client_id": CLIENT_ID,
            "refresh_token": token,
            "scope": SCOPE,
        },
    )


def xbox_live(ms_access_token):
    result = request(
        "https://user.auth.xboxlive.com/user/authenticate",
        method="POST",
        data={
            "Properties": {
                "AuthMethod": "RPS",
                "SiteName": "user.auth.xboxlive.com",
                "RpsTicket": f"d={ms_access_token}",
            },
            "RelyingParty": "http://auth.xboxlive.com",
            "TokenType": "JWT",
        },
    )
    if "Token" not in result:
        raise RuntimeError(f"XBL 认证失败: {result}")
    return result["Token"], result["DisplayClaims"]["xui"][0]["uhs"]


def xsts(xbl_token):
    result = request(
        "https://xsts.auth.xboxlive.com/xsts/authorize",
        method="POST",
        data={
            "Properties": {"SandboxId": "RETAIL", "UserTokens": [xbl_token]},
            "RelyingParty": "rp://api.minecraftservices.com/",
            "TokenType": "JWT",
        },
    )
    if "Token" not in result:
        raise RuntimeError(f"XSTS 失败 (XErr={result.get('XErr')}): {result.get('Message')}")
    return result["Token"], result["DisplayClaims"]["xui"][0]["uhs"]


def minecraft_login(uhs, xsts_token):
    result = request(
        "https://api.minecraftservices.com/authentication/login_with_xbox",
        method="POST",
        data={"identityToken": f"XBL3.0 x={uhs};{xsts_token}"},
    )
    if "access_token" not in result:
        raise RuntimeError(f"Minecraft 登录失败: {result}")
    return result["access_token"]


def bearer_get(url, token):
    return request(url, headers={"Authorization": f"Bearer {token}"})


def save(ms_refresh_token):
    with open(STORE, "w", encoding="utf-8") as fh:
        json.dump({"refresh_token": ms_refresh_token}, fh)
    os.chmod(STORE, 0o600)
    print(f"refresh_token 已保存到 {STORE} (权限 600)")


def load():
    with open(STORE, encoding="utf-8") as fh:
        return json.load(fh)["refresh_token"]


def is_premium(mc_token):
    """真正的「正版验证」：查这个 Minecraft token 对应的账号是否拥有游戏。"""
    owned = bearer_get("https://api.minecraftservices.com/entitlements/mcstore", mc_token)
    names = {item.get("name") for item in owned.get("items", [])}
    return bool(names & {"game_minecraft", "product_minecraft"}), sorted(names)


def authenticate(ms):
    """拿到微软 access token 之后的公共链路。"""
    xbl, _ = xbox_live(ms["access_token"])
    xsts_token, uhs = xsts(xbl)
    mc = minecraft_login(uhs, xsts_token)
    premium, names = is_premium(mc)
    profile = bearer_get("https://api.minecraftservices.com/minecraft/profile", mc)
    print(json.dumps(
        {
            "正版": premium,
            "entitlements": names,
            "profile": profile,
            "minecraft_access_token": mc[:24] + "...(24h 有效)",
        },
        ensure_ascii=False,
        indent=2,
    ))


def main():
    mode = sys.argv[1] if len(sys.argv) > 1 else "check"
    if mode == "check":
        check(sys.argv[2] if len(sys.argv) > 2 else "Notch")
    elif mode == "login":
        device = device_code()
        if "verification_uri" not in device:
            raise RuntimeError(f"申请设备码失败: {device}")
        print(f"请在浏览器打开: {device['verification_uri']}")
        print(f"并输入代码:   {device['user_code']}")
        print("等待登录...")
        ms = poll_token(device, device.get("interval", 5))
        if "refresh_token" in ms:
            save(ms["refresh_token"])
        authenticate(ms)
    elif mode == "refresh":
        authenticate(refresh_token(load()))
    elif mode == "ms-token":
        # 只拿原始微软 OAuth token，不往下走 XBL/XSTS/Minecraft，方便给别处用。
        device = device_code()
        print(f"请在浏览器打开: {device['verification_uri']}")
        print(f"并输入代码:   {device['user_code']}")
        ms = poll_token(device, device.get("interval", 5))
        if "refresh_token" in ms:
            save(ms["refresh_token"])
        print(json.dumps({
            "access_token": ms["access_token"],
            "refresh_token": ms.get("refresh_token"),
            "expires_in": ms.get("expires_in"),
        }, indent=2))
    else:
        raise SystemExit(__doc__)


if __name__ == "__main__":
    main()
