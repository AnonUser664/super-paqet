"""Compare persistent TCP request latency across one isolated benchmark link."""
import concurrent.futures
import json
import math
import select
import socket
import sys
import time

REQUEST = b"GET / HTTP/1.1\r\nHost: bench\r\n\r\n"
BODY = b"super-paqet benchmark\n"


def exchange(connections, reverse):
    """Time from a common start to each complete response, alternating send order."""
    replies = {sock: bytearray() for sock in connections}
    elapsed = {}
    start = time.monotonic_ns()
    for sock in reversed(connections) if reverse else connections:
        sock.sendall(REQUEST)
    while replies:
        remaining = 5 - (time.monotonic_ns() - start) / 1e9
        if remaining <= 0:
            raise TimeoutError("incomplete paired response")
        ready, _, _ = select.select(list(replies), [], [], remaining)
        arrived = (time.monotonic_ns() - start) / 1000
        for sock in ready:
            chunk = sock.recv(4096)
            if not chunk:
                raise EOFError("benchmark connection closed")
            buf = replies[sock]
            buf.extend(chunk)
            if len(buf) > 4096:
                raise ValueError("oversized response")
            if buf.endswith(BODY):
                headers, _, body = buf.partition(b"\r\n\r\n")
                if not headers.startswith(b"HTTP/1.1 200 ") or body != BODY:
                    raise ValueError("invalid benchmark response")
                elapsed[sock] = arrived
                del replies[sock]
    return tuple(elapsed[sock] for sock in connections)


def probe(index, start, end):
    samples = []
    with socket.create_connection(("198.18.0.2", 18080), timeout=5) as direct, \
            socket.create_connection(("127.0.0.1", 28080), timeout=5) as tunnel:
        pair = direct, tunnel
        for sock in pair:
            sock.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
        exchange(pair, index % 2)
        time.sleep(max(0, start - time.monotonic()) + index * .001)
        while time.monotonic() < end:
            samples.append(exchange(pair, (index + len(samples)) % 2))
            time.sleep(.01)
    if not samples:
        raise RuntimeError("no steady-state response pairs")
    return samples


def summarize(samples):
    def quantiles(values):
        ordered = sorted(values)
        return {name: round(ordered[math.ceil(q * len(ordered)) - 1], 1)
                for name, q in (("p50", .5), ("p95", .95), ("p99", .99), ("max", 1))}

    added = [tunnel - direct for direct, tunnel in samples]
    return {"pairs": len(samples),
            "direct_us": quantiles(direct for direct, _ in samples),
            "tunnel_us": quantiles(tunnel for _, tunnel in samples),
            "added_us": quantiles(added),
            "over_20ms": sum(delta > 20000 for delta in added)}


if __name__ == "__main__":
    workers, seconds = map(int, sys.argv[1:])
    now = time.monotonic()
    with concurrent.futures.ThreadPoolExecutor(workers) as pool:
        futures = [pool.submit(probe, i, now + 1, now + seconds - 1) for i in range(workers)]
        groups = [f.result() for f in futures]
    print(json.dumps({"mode": "paired_rtt", **summarize([p for group in groups for p in group]),
                      "per_connection": [summarize(group) for group in groups]}))
