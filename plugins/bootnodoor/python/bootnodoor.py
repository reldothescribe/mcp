"""Bootnodoor bootnode discovery access.

Query the Bootnodoor bootnode discovery API and generate deep links.
Network URLs are discovered from cartographoor via environment variables.

Bootnodoor provides:
- Execution Layer (EL) bootnodes via discv4
- Consensus Layer (CL) bootnodes via discv5
- Local ENR (Ethereum Node Record) in base64 format
- Local enode URL for execution layer

Example:
    from ethpandaops import bootnodoor

    networks = bootnodoor.list_networks()
    enr = bootnodoor.get_enr("holesky")
    link = bootnodoor.link_bootnodoor("holesky")
"""

import json
import os
from typing import Any

import httpx

_NETWORKS: dict[str, str] | None = None
_TIMEOUT = httpx.Timeout(connect=5.0, read=30.0, write=10.0, pool=5.0)


def _load_networks() -> dict[str, str]:
    """Load network -> Bootnodoor URL mapping from environment."""
    global _NETWORKS
    if _NETWORKS is not None:
        return _NETWORKS

    raw = os.environ.get("ETHPANDAOPS_BOOTNODOOR_NETWORKS", "")
    if not raw:
        _NETWORKS = {}
        return _NETWORKS

    try:
        _NETWORKS = json.loads(raw)
    except json.JSONDecodeError as e:
        raise ValueError(f"Invalid ETHPANDAOPS_BOOTNODOOR_NETWORKS JSON: {e}") from e

    return _NETWORKS


def _get_url(network: str) -> str:
    """Get Bootnodoor base URL for a network."""
    networks = _load_networks()
    if network not in networks:
        raise ValueError(f"Unknown network '{network}'. Available: {list(networks.keys())}")
    return networks[network]


def _api_get(network: str, path: str, params: dict[str, Any] | None = None) -> dict[str, Any]:
    """Make GET request to Bootnodoor API."""
    url = f"{_get_url(network)}{path}"
    with httpx.Client(timeout=_TIMEOUT) as client:
        resp = client.get(url, params=params)
        resp.raise_for_status()
        return resp.json()


def _text_get(network: str, path: str) -> str:
    """Make GET request to Bootnodoor API and return raw text."""
    url = f"{_get_url(network)}{path}"
    with httpx.Client(timeout=_TIMEOUT) as client:
        resp = client.get(url)
        resp.raise_for_status()
        return resp.text


# Network discovery


def list_networks() -> list[dict[str, str]]:
    """List networks with Bootnodoor bootnode services."""
    return [{"name": n, "bootnodoor_url": u} for n, u in sorted(_load_networks().items())]


def get_base_url(network: str) -> str:
    """Get Bootnodoor base URL for a network."""
    return _get_url(network)


# API queries


def get_enr(network: str) -> str:
    """Get local bootnode ENR in base64 format.
    
    The ENR (Ethereum Node Record) contains the node's public key,
    IP address, port, and other metadata needed for peer discovery.
    """
    return _text_get(network, "/enr").strip()


def get_enode(network: str) -> str:
    """Get local enode URL (EL format).
    
    The enode URL is used for execution layer peer discovery.
    Format: enode://<pubkey>@<ip>:<port>
    """
    return _text_get(network, "/enode").strip()


def list_el_nodes(network: str) -> list[dict[str, Any]]:
    """List execution layer (EL) bootnodes.
    
    Returns a list of EL nodes known to this bootnode,
    including their ENRs, IP addresses, ports, and fork IDs.
    """
    return _api_get(network, "/api/el-nodes")


def list_cl_nodes(network: str) -> list[dict[str, Any]]:
    """List consensus layer (CL) bootnodes.
    
    Returns a list of CL nodes known to this bootnode,
    including their ENRs, IP addresses, ports, and fork digests.
    """
    return _api_get(network, "/api/cl-nodes")


# Deep links


def link_bootnodoor(network: str) -> str:
    """Generate link to Bootnodoor dashboard."""
    return _get_url(network)


def link_el_nodes(network: str) -> str:
    """Generate link to EL nodes page."""
    return f"{_get_url(network)}/el-nodes"


def link_cl_nodes(network: str) -> str:
    """Generate link to CL nodes page."""
    return f"{_get_url(network)}/cl-nodes"
