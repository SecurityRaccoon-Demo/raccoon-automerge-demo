import idna

def encode_host(host: str) -> str:
    return idna.encode(host).decode("ascii")


if __name__ == "__main__":
    print(encode_host("example.com"))
