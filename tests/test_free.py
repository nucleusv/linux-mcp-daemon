"""Check disk and RAM accounting through a configured linuxctl connection."""

import json
import math
import os
import subprocess


def get(*args):
    command = [os.environ.get("LINUXCTL", "linuxctl"), "get", *args, "-o", "json"]
    return json.loads(subprocess.check_output(command, timeout=20))


def main():
    disk = get("disks", "free", "/")
    used, available = disk["used_bytes"], disk["free_bytes"]
    usable = used + available
    reserved = disk["total_bytes"] - usable
    percent = 100 * used / usable if usable else 0
    if reserved < 0 or not math.isclose(percent, disk["use_percent"]):
        raise ValueError(f"inconsistent disk usage: {disk}")
    expected = os.environ.get("EXPECTED_RESERVED_BYTES")
    if expected is not None and reserved != int(expected):
        raise ValueError(f"reserved bytes: expected {expected}, got {reserved}")
    print(f"disk used={used} available={available} reserved={reserved} percent={percent:.3f}")

    ram = get("memory", "usage")
    if ram["used"] != ram["total"] - ram["available"]:
        raise ValueError(f"inconsistent RAM usage: {ram}")
    print(f"RAM used={ram['used']} available={ram['available']} total={ram['total']}")


if __name__ == "__main__":
    main()
