import argparse
import json
import os
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import subprocess
import time
from urllib.error import HTTPError
from urllib.request import Request, urlopen
from uuid import uuid4


BASE_URL = os.getenv("BASE_URL", "http://127.0.0.1:8080")
USER = f"e2e-{uuid4()}"
OTHER = f"other-{uuid4()}"


def api(path, payload=None, status=200, user=USER):
    headers = {"Content-Type": "application/json"}
    if user:
        headers["X-User-ID"] = user
    body = None if payload is None else json.dumps(payload).encode()
    request = Request(BASE_URL + "/api/v1/" + path, body, headers)
    try:
        response = urlopen(request, timeout=10)
    except HTTPError as error:
        response = error
    with response:
        data = response.read()
        assert response.status == status, (path, response.status, data)
        return json.loads(data)


def order(amount, user=USER):
    data = api("orders", {"amount": amount, "description": "Термокружка"}, 201, user)
    assert data["status"] == "NEW"
    return data["id"]


def wait_result(order_id, user=USER):
    deadline = time.monotonic() + 45
    while time.monotonic() < deadline:
        data = api("orders/" + order_id, user=user)
        if data["status"] != "NEW":
            return data
        time.sleep(0.15)
    raise TimeoutError(order_id)


def check_scenarios():
    for path in ["accounts/balance", "orders"]:
        api(path, status=400, user=None)
    api("accounts/balance", status=404)
    api("accounts/top-up", {"amount": 1}, 404)
    assert api("accounts", {}, 201)["balance"] == 0
    api("accounts", {}, 409)
    for amount in [0, -1, 0.5, "100", 2**63]:
        api("accounts/top-up", {"amount": amount}, 400)
        api("orders", {"amount": amount, "description": "test"}, 400)
    api("orders", {"amount": 1, "description": " "}, 400)
    assert api("orders") == []
    assert api("accounts/top-up", {"amount": 100000})["balance"] == 100000
    paid = order(45000)
    assert wait_result(paid)["status"] == "FINISHED"
    api("orders/" + paid, status=404, user=OTHER)
    assert api("orders", user=OTHER) == []
    for user, reason in [(USER, "INSUFFICIENT_FUNDS"), (OTHER, "ACCOUNT_NOT_FOUND")]:
        result = wait_result(order(55001, user), user)
        assert result["status"] == "CANCELLED" and result["reason"] == reason
    assert api("accounts/balance")["balance"] == 55000
    assert len(api("orders")) == 2
    print("OK: validation, isolation, success and both failures")


def check_concurrency():
    with ThreadPoolExecutor(max_workers=12) as pool:
        credits = [pool.submit(api, "accounts/top-up", {"amount": 100}) for _ in range(30)]
        orders = [pool.submit(order, 3000) for _ in range(15)]
        for future in credits:
            future.result()
        orders.extend(pool.submit(order, 3000) for _ in range(10))
        results = list(pool.map(wait_result, [future.result() for future in orders]))
    paid = sum(item["status"] == "FINISHED" for item in results)
    assert paid == 19, results
    assert all(item.get("reason") == "INSUFFICIENT_FUNDS" for item in results if item["status"] != "FINISHED")
    assert api("accounts/balance")["balance"] == 55000 + 30 * 100 - 19 * 3000
    print("OK: 30 concurrent credits, 25 orders, 19 debits, 1000 kopecks left")


def compose(*args):
    subprocess.run(["docker", "compose", *args], cwd=Path(__file__).resolve().parents[1], check=True)


def check_recovery():
    compose("stop", "rabbitmq")
    try:
        pending = order(1000)
        time.sleep(1)
        assert api("orders/" + pending)["status"] == "NEW"
        assert api("accounts/balance")["balance"] == 1000
        compose("restart", "orders-service")
    finally:
        compose("start", "rabbitmq")
    assert wait_result(pending)["status"] == "FINISHED"
    assert api("accounts/balance")["balance"] == 0
    print("OK: broker outage, restart of Orders and recovery from persistent outbox")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--recovery", action="store_true")
    args = parser.parse_args()
    check_scenarios()
    check_concurrency()
    if args.recovery:
        check_recovery()
