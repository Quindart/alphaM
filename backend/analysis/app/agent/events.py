import json

from app.grpc.gen.alpham.v1 import chat_pb2


def token(text: str) -> chat_pb2.ChatEvent:
    return chat_pb2.ChatEvent(token=chat_pb2.TokenEvent(text=text))


def tool_step(id: str, name: str, label: str, status: str, ms: int = 0) -> chat_pb2.ChatEvent:
    return chat_pb2.ChatEvent(tool_step=chat_pb2.ToolStepEvent(id=id, name=name, label=label, status=status, ms=ms))


def block(b: dict) -> chat_pb2.ChatEvent:
    return chat_pb2.ChatEvent(block=chat_pb2.BlockEvent(id=b["id"], type=b["type"], v=b["v"],
                                                        payload_json=json.dumps(b["payload"], ensure_ascii=False)))


def notice(level: str, text: str) -> chat_pb2.ChatEvent:
    return block({"id": "notice", "type": "notice", "v": 1, "payload": {"level": level, "text": text}})
