import base64
import os

from cryptography.hazmat.primitives.ciphers.aead import AESGCM


class CryptoError(Exception):
    pass


def _parse_key(key: str) -> bytes:
    if len(key) == 32:
        return key.encode("utf-8")

    try:
        raw = base64.b64decode(key)
    except Exception as exc:
        raise CryptoError("ACCESS_TOKEN_ENC_KEY must be 32 chars or base64(32 bytes)") from exc

    if len(raw) != 32:
        raise CryptoError("ACCESS_TOKEN_ENC_KEY must decode to 32 bytes")
    return raw


def decrypt_access_token(encrypted: str, key: str) -> str:
    if not encrypted:
        raise CryptoError("empty encrypted token")

    raw_key = _parse_key(key)

    try:
        payload = base64.b64decode(encrypted)
    except Exception as exc:
        raise CryptoError("invalid encrypted token encoding") from exc

    nonce_size = 12
    if len(payload) < nonce_size:
        raise CryptoError("ciphertext too short")

    nonce = payload[:nonce_size]
    ciphertext = payload[nonce_size:]

    try:
        plain = AESGCM(raw_key).decrypt(nonce, ciphertext, None)
    except Exception as exc:
        raise CryptoError("access token decrypt failed") from exc

    return plain.decode("utf-8")


def encrypt_access_token(plain: str, key: str) -> str:
    if not plain:
        raise CryptoError("empty access token")

    raw_key = _parse_key(key)
    nonce = os.urandom(12)
    ciphertext = AESGCM(raw_key).encrypt(nonce, plain.encode("utf-8"), None)
    payload = nonce + ciphertext
    return base64.b64encode(payload).decode("utf-8")
