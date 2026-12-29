#!/usr/bin/env python3
"""Sign an unsigned HarmonyOS HAP with AppGallery Connect materials.

The signing config is a local JSON file (kept outside version control), e.g.
frontend/ohos/.sign/manual-sign.json:

    {
      "keystore": "homekeeper.p12",
      "keystorePassword": "...",
      "keyAlias": "homekeeper",
      "keyPassword": "...",
      "certificate": "homekeeper.cer",
      "profile": "homekeeper.p7b"
    }

Relative paths in the config are resolved against the config file directory.
This tool uses the SDK's hap-sign-tool directly; it deliberately does not use
Hvigor's sign-config.json5, whose passwords must be encrypted by DevEco.
"""

from __future__ import annotations

import argparse
import json
import os
import shutil
import subprocess
import sys
import tempfile
import zipfile
from pathlib import Path
from typing import NoReturn

REQUIRED_FIELDS = (
    "keystore",
    "keystorePassword",
    "keyAlias",
    "keyPassword",
    "certificate",
    "profile",
)


def fail(message: str) -> NoReturn:
    print(f"error: {message}", file=sys.stderr)
    raise SystemExit(1)


def find_java() -> str:
    java_home = os.environ.get("JAVA_HOME")
    if java_home:
        candidate = Path(java_home) / "bin" / "java"
        if candidate.is_file():
            return str(candidate)
    java = shutil.which("java")
    if not java:
        fail("java not found; set JAVA_HOME or add java to PATH")
    return java


def find_sign_tool(override: str | None) -> Path:
    if override:
        tool = Path(override)
    else:
        tool_env = os.environ.get("OHOS_SIGN_TOOL")
        if tool_env:
            tool = Path(tool_env)
        else:
            sdk_home = os.environ.get("HOS_SDK_HOME")
            if not sdk_home:
                fail(
                    "set HOS_SDK_HOME (or OHOS_SIGN_TOOL) to the HarmonyOS SDK, "
                    "e.g. export HOS_SDK_HOME=<command-line-tools>/sdk"
                )
            tool = (
                Path(sdk_home)
                / "default"
                / "openharmony"
                / "toolchains"
                / "lib"
                / "hap-sign-tool.jar"
            )
    if not tool.is_file():
        fail(f"hap-sign-tool.jar not found: {tool}")
    return tool


def load_config(config_path: Path) -> tuple[dict, Path]:
    if not config_path.is_file():
        fail(f"signing config not found: {config_path}")
    try:
        data = json.loads(config_path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as error:
        fail(f"invalid JSON in {config_path}: {error}")
    if not isinstance(data, dict):
        fail(f"signing config must be a JSON object: {config_path}")
    missing = [field for field in REQUIRED_FIELDS if not data.get(field)]
    if missing:
        fail(f"missing fields in {config_path}: {', '.join(missing)}")
    mode = config_path.stat().st_mode
    if mode & 0o077:
        print(
            f"warning: {config_path} is readable by other users; chmod 600 it",
            file=sys.stderr,
        )
    return data, config_path.parent


def resolve(config_dir: Path, value: str) -> Path:
    path = Path(value).expanduser()
    return path if path.is_absolute() else (config_dir / path)


def compatible_version(hap: Path) -> int:
    with zipfile.ZipFile(hap) as archive:
        with archive.open("pack.info") as info:
            data = json.load(info)
    for module in data.get("summary", {}).get("modules", []):
        api = module.get("apiVersion", {}).get("compatible")
        if isinstance(api, int):
            return api
    fail(f"cannot read compatible API version from {hap}")


def run(command: list[str]) -> subprocess.CompletedProcess[str]:
    return subprocess.run(command, text=True, capture_output=True, check=False)


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Sign a HarmonyOS HAP using AGC certificate/profile materials."
    )
    parser.add_argument("--config", required=True, type=Path)
    parser.add_argument("--hap", required=True, type=Path)
    parser.add_argument("--out", type=Path)
    parser.add_argument("--sign-tool", help="path to hap-sign-tool.jar")
    args = parser.parse_args()

    config, config_dir = load_config(args.config.expanduser())
    hap = args.hap.expanduser()
    if not hap.is_file():
        fail(f"unsigned HAP not found: {hap}")

    keystore = resolve(config_dir, config["keystore"])
    certificate = resolve(config_dir, config["certificate"])
    profile = resolve(config_dir, config["profile"])
    for label, path in (
        ("keystore", keystore),
        ("certificate", certificate),
        ("profile", profile),
    ):
        if not path.is_file():
            fail(f"{label} not found: {path}")

    output = args.out
    if output is None:
        name = hap.name
        output = hap.with_name(
            name[: -len("-unsigned.hap")] + "-signed.hap"
            if name.endswith("-unsigned.hap")
            else name[:-4] + "-signed.hap"
        )
    output = output.expanduser().resolve()
    if output == hap.resolve():
        fail("input and output HAP must be different files")

    api_version = int(config.get("compatibleVersion") or compatible_version(hap))
    sign_code = int(config.get("signCode", 1))
    tool = find_sign_tool(args.sign_tool)
    java = find_java()

    output.parent.mkdir(parents=True, exist_ok=True)
    fd, temporary_name = tempfile.mkstemp(
        prefix=f".{output.name}.", suffix=".tmp.hap", dir=output.parent
    )
    os.close(fd)
    temporary = Path(temporary_name)
    temporary.unlink()

    try:
        sign = run(
            [
                java,
                "-jar",
                str(tool),
                "sign-app",
                "-mode",
                "localSign",
                "-keyAlias",
                config["keyAlias"],
                "-keyPwd",
                config["keyPassword"],
                "-appCertFile",
                str(certificate),
                "-profileFile",
                str(profile),
                "-inFile",
                str(hap),
                "-outFile",
                str(temporary),
                "-signAlg",
                "SHA256withECDSA",
                "-keystoreFile",
                str(keystore),
                "-keystorePwd",
                config["keystorePassword"],
                "-compatibleVersion",
                str(api_version),
                "-signCode",
                str(sign_code),
            ]
        )
        if sign.returncode != 0 or not temporary.is_file():
            print(sign.stdout, end="")
            print(sign.stderr, end="", file=sys.stderr)
            fail(f"hap-sign-tool sign-app failed (exit {sign.returncode})")

        with tempfile.TemporaryDirectory(prefix="homekeeper-verify-") as verify_dir:
            verify = run(
                [
                    java,
                    "-jar",
                    str(tool),
                    "verify-app",
                    "-inFile",
                    str(temporary),
                    "-outCertChain",
                    str(Path(verify_dir) / "certchain.cer"),
                    "-outProfile",
                    str(Path(verify_dir) / "profile.p7b"),
                ]
            )
            if verify.returncode != 0:
                print(verify.stdout, end="")
                print(verify.stderr, end="", file=sys.stderr)
                fail(f"hap-sign-tool verify-app failed (exit {verify.returncode})")

        os.replace(temporary, output)
    finally:
        if temporary.exists():
            temporary.unlink()

    print(f"signed HAP: {output}")
    print(f"compatible API: {api_version}, signCode: {sign_code}")
    print(f"size: {output.stat().st_size} bytes")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
