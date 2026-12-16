import json
import pathlib

import pytest

from app.pipeline import graph as G
from app.pipeline.registry import NODES

TEMPLATES = pathlib.Path(__file__).resolve().parents[2] / "api" / "internal" / "service" / "pipeline_templates"


@pytest.mark.parametrize("name", ["market_overview", "symbol_analysis"])
def test_template_is_valid(name):
    data = json.loads((TEMPLATES / f"{name}.json").read_text())
    assert G.validate(G.parse(data["graph"]), NODES) == []
