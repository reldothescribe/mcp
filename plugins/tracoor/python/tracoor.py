"""Tracoor Ethereum debugging data aggregator access.

Query the Tracoor API for beacon states, beacon blocks, execution traces,
bad blocks, and other debugging data. Network URLs are discovered from
cartographoor via environment variables.

Example:
    from ethpandaops import tracoor

    networks = tracoor.list_networks()
    bad_blocks = tracoor.list_beacon_bad_blocks("holesky", limit=10)
    link = tracoor.link_beacon_bad_block("holesky", bad_blocks[0]['id'])
"""

import json
import os
from typing import Any

import httpx

_NETWORKS: dict[str, str] | None = None
_TIMEOUT = httpx.Timeout(connect=5.0, read=30.0, write=10.0, pool=5.0)


def _load_networks() -> dict[str, str]:
    """Load network -> Tracoor URL mapping from environment."""
    global _NETWORKS
    if _NETWORKS is not None:
        return _NETWORKS

    raw = os.environ.get("ETHPANDAOPS_TRACOOR_NETWORKS", "")
    if not raw:
        _NETWORKS = {}
        return _NETWORKS

    try:
        _NETWORKS = json.loads(raw)
    except json.JSONDecodeError as e:
        raise ValueError(f"Invalid ETHPANDAOPS_TRACOOR_NETWORKS JSON: {e}") from e

    return _NETWORKS


def _get_url(network: str) -> str:
    """Get Tracoor base URL for a network."""
    networks = _load_networks()
    if network not in networks:
        raise ValueError(f"Unknown network '{network}'. Available: {list(networks.keys())}")
    return networks[network]


def _api_get(network: str, path: str, params: dict[str, Any] | None = None) -> dict[str, Any]:
    """Make GET request to Tracoor API."""
    url = f"{_get_url(network)}/api/v1{path}"
    with httpx.Client(timeout=_TIMEOUT) as client:
        resp = client.get(url, params=params)
        resp.raise_for_status()
        return resp.json()


# Network discovery


def list_networks() -> list[dict[str, str]]:
    """List networks with Tracoor instances."""
    return [{"name": n, "tracoor_url": u} for n, u in sorted(_load_networks().items())]


def get_base_url(network: str) -> str:
    """Get Tracoor base URL for a network."""
    return _get_url(network)


# Beacon States


def list_beacon_states(
    network: str,
    node: str | None = None,
    slot: int | None = None,
    epoch: int | None = None,
    state_root: str | None = None,
    node_version: str | None = None,
    beacon_implementation: str | None = None,
    before: str | None = None,
    after: str | None = None,
    limit: int = 100,
    offset: int = 0,
    order_by: str = "",
) -> list[dict[str, Any]]:
    """List beacon states with optional filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        slot: Filter by slot number
        epoch: Filter by epoch number
        state_root: Filter by state root
        node_version: Filter by node version
        beacon_implementation: Filter by beacon implementation (e.g., "lighthouse", "prysm")
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)
        limit: Maximum number of results
        offset: Offset for pagination
        order_by: Order by field

    Returns:
        List of beacon state records
    """
    params: dict[str, Any] = {"pagination.limit": limit, "pagination.offset": offset}
    if node:
        params["node"] = node
    if slot is not None:
        params["slot"] = slot
    if epoch is not None:
        params["epoch"] = epoch
    if state_root:
        params["state_root"] = state_root
    if node_version:
        params["node_version"] = node_version
    if beacon_implementation:
        params["beacon_implementation"] = beacon_implementation
    if before:
        params["before"] = before
    if after:
        params["after"] = after
    if order_by:
        params["pagination.order_by"] = order_by

    resp = _api_get(network, "/beacon/states", params)
    return resp.get("beacon_states", [])


def count_beacon_states(
    network: str,
    node: str | None = None,
    slot: int | None = None,
    epoch: int | None = None,
    state_root: str | None = None,
    node_version: str | None = None,
    beacon_implementation: str | None = None,
    before: str | None = None,
    after: str | None = None,
) -> int:
    """Count beacon states matching filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        slot: Filter by slot number
        epoch: Filter by epoch number
        state_root: Filter by state root
        node_version: Filter by node version
        beacon_implementation: Filter by beacon implementation
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)

    Returns:
        Count of matching beacon states
    """
    params: dict[str, Any] = {}
    if node:
        params["node"] = node
    if slot is not None:
        params["slot"] = slot
    if epoch is not None:
        params["epoch"] = epoch
    if state_root:
        params["state_root"] = state_root
    if node_version:
        params["node_version"] = node_version
    if beacon_implementation:
        params["beacon_implementation"] = beacon_implementation
    if before:
        params["before"] = before
    if after:
        params["after"] = after

    resp = _api_get(network, "/beacon/states/count", params)
    count = resp.get("count")
    return count if count is not None else 0


# Beacon Blocks


def list_beacon_blocks(
    network: str,
    node: str | None = None,
    slot: int | None = None,
    epoch: int | None = None,
    block_root: str | None = None,
    node_version: str | None = None,
    beacon_implementation: str | None = None,
    before: str | None = None,
    after: str | None = None,
    limit: int = 100,
    offset: int = 0,
    order_by: str = "",
) -> list[dict[str, Any]]:
    """List beacon blocks with optional filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        slot: Filter by slot number
        epoch: Filter by epoch number
        block_root: Filter by block root
        node_version: Filter by node version
        beacon_implementation: Filter by beacon implementation
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)
        limit: Maximum number of results
        offset: Offset for pagination
        order_by: Order by field

    Returns:
        List of beacon block records
    """
    params: dict[str, Any] = {"pagination.limit": limit, "pagination.offset": offset}
    if node:
        params["node"] = node
    if slot is not None:
        params["slot"] = slot
    if epoch is not None:
        params["epoch"] = epoch
    if block_root:
        params["block_root"] = block_root
    if node_version:
        params["node_version"] = node_version
    if beacon_implementation:
        params["beacon_implementation"] = beacon_implementation
    if before:
        params["before"] = before
    if after:
        params["after"] = after
    if order_by:
        params["pagination.order_by"] = order_by

    resp = _api_get(network, "/beacon/blocks", params)
    return resp.get("beacon_blocks", [])


def count_beacon_blocks(
    network: str,
    node: str | None = None,
    slot: int | None = None,
    epoch: int | None = None,
    block_root: str | None = None,
    node_version: str | None = None,
    beacon_implementation: str | None = None,
    before: str | None = None,
    after: str | None = None,
) -> int:
    """Count beacon blocks matching filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        slot: Filter by slot number
        epoch: Filter by epoch number
        block_root: Filter by block root
        node_version: Filter by node version
        beacon_implementation: Filter by beacon implementation
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)

    Returns:
        Count of matching beacon blocks
    """
    params: dict[str, Any] = {}
    if node:
        params["node"] = node
    if slot is not None:
        params["slot"] = slot
    if epoch is not None:
        params["epoch"] = epoch
    if block_root:
        params["block_root"] = block_root
    if node_version:
        params["node_version"] = node_version
    if beacon_implementation:
        params["beacon_implementation"] = beacon_implementation
    if before:
        params["before"] = before
    if after:
        params["after"] = after

    resp = _api_get(network, "/beacon/blocks/count", params)
    count = resp.get("count")
    return count if count is not None else 0


# Beacon Bad Blocks


def list_beacon_bad_blocks(
    network: str,
    node: str | None = None,
    slot: int | None = None,
    epoch: int | None = None,
    block_root: str | None = None,
    node_version: str | None = None,
    beacon_implementation: str | None = None,
    before: str | None = None,
    after: str | None = None,
    limit: int = 100,
    offset: int = 0,
    order_by: str = "",
) -> list[dict[str, Any]]:
    """List beacon bad blocks with optional filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        slot: Filter by slot number
        epoch: Filter by epoch number
        block_root: Filter by block root
        node_version: Filter by node version
        beacon_implementation: Filter by beacon implementation
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)
        limit: Maximum number of results
        offset: Offset for pagination
        order_by: Order by field

    Returns:
        List of beacon bad block records
    """
    params: dict[str, Any] = {"pagination.limit": limit, "pagination.offset": offset}
    if node:
        params["node"] = node
    if slot is not None:
        params["slot"] = slot
    if epoch is not None:
        params["epoch"] = epoch
    if block_root:
        params["block_root"] = block_root
    if node_version:
        params["node_version"] = node_version
    if beacon_implementation:
        params["beacon_implementation"] = beacon_implementation
    if before:
        params["before"] = before
    if after:
        params["after"] = after
    if order_by:
        params["pagination.order_by"] = order_by

    resp = _api_get(network, "/beacon/bad_blocks", params)
    return resp.get("beacon_bad_blocks", [])


def count_beacon_bad_blocks(
    network: str,
    node: str | None = None,
    slot: int | None = None,
    epoch: int | None = None,
    block_root: str | None = None,
    node_version: str | None = None,
    beacon_implementation: str | None = None,
    before: str | None = None,
    after: str | None = None,
) -> int:
    """Count beacon bad blocks matching filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        slot: Filter by slot number
        epoch: Filter by epoch number
        block_root: Filter by block root
        node_version: Filter by node version
        beacon_implementation: Filter by beacon implementation
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)

    Returns:
        Count of matching beacon bad blocks
    """
    params: dict[str, Any] = {}
    if node:
        params["node"] = node
    if slot is not None:
        params["slot"] = slot
    if epoch is not None:
        params["epoch"] = epoch
    if block_root:
        params["block_root"] = block_root
    if node_version:
        params["node_version"] = node_version
    if beacon_implementation:
        params["beacon_implementation"] = beacon_implementation
    if before:
        params["before"] = before
    if after:
        params["after"] = after

    resp = _api_get(network, "/beacon/bad_blocks/count", params)
    count = resp.get("count")
    return count if count is not None else 0


# Beacon Bad Blobs


def list_beacon_bad_blobs(
    network: str,
    node: str | None = None,
    slot: int | None = None,
    epoch: int | None = None,
    block_root: str | None = None,
    node_version: str | None = None,
    beacon_implementation: str | None = None,
    index: int | None = None,
    before: str | None = None,
    after: str | None = None,
    limit: int = 100,
    offset: int = 0,
    order_by: str = "",
) -> list[dict[str, Any]]:
    """List beacon bad blobs with optional filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        slot: Filter by slot number
        epoch: Filter by epoch number
        block_root: Filter by block root
        node_version: Filter by node version
        beacon_implementation: Filter by beacon implementation
        index: Filter by blob index
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)
        limit: Maximum number of results
        offset: Offset for pagination
        order_by: Order by field

    Returns:
        List of beacon bad blob records
    """
    params: dict[str, Any] = {"pagination.limit": limit, "pagination.offset": offset}
    if node:
        params["node"] = node
    if slot is not None:
        params["slot"] = slot
    if epoch is not None:
        params["epoch"] = epoch
    if block_root:
        params["block_root"] = block_root
    if node_version:
        params["node_version"] = node_version
    if beacon_implementation:
        params["beacon_implementation"] = beacon_implementation
    if index is not None:
        params["index"] = index
    if before:
        params["before"] = before
    if after:
        params["after"] = after
    if order_by:
        params["pagination.order_by"] = order_by

    resp = _api_get(network, "/beacon/bad_blobs", params)
    return resp.get("beacon_bad_blobs", [])


def count_beacon_bad_blobs(
    network: str,
    node: str | None = None,
    slot: int | None = None,
    epoch: int | None = None,
    block_root: str | None = None,
    node_version: str | None = None,
    beacon_implementation: str | None = None,
    index: int | None = None,
    before: str | None = None,
    after: str | None = None,
) -> int:
    """Count beacon bad blobs matching filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        slot: Filter by slot number
        epoch: Filter by epoch number
        block_root: Filter by block root
        node_version: Filter by node version
        beacon_implementation: Filter by beacon implementation
        index: Filter by blob index
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)

    Returns:
        Count of matching beacon bad blobs
    """
    params: dict[str, Any] = {}
    if node:
        params["node"] = node
    if slot is not None:
        params["slot"] = slot
    if epoch is not None:
        params["epoch"] = epoch
    if block_root:
        params["block_root"] = block_root
    if node_version:
        params["node_version"] = node_version
    if beacon_implementation:
        params["beacon_implementation"] = beacon_implementation
    if index is not None:
        params["index"] = index
    if before:
        params["before"] = before
    if after:
        params["after"] = after

    resp = _api_get(network, "/beacon/bad_blobs/count", params)
    count = resp.get("count")
    return count if count is not None else 0


# Execution Block Traces


def list_execution_block_traces(
    network: str,
    node: str | None = None,
    block_number: int | None = None,
    block_hash: str | None = None,
    execution_implementation: str | None = None,
    node_version: str | None = None,
    before: str | None = None,
    after: str | None = None,
    limit: int = 100,
    offset: int = 0,
    order_by: str = "",
) -> list[dict[str, Any]]:
    """List execution block traces with optional filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        block_number: Filter by block number
        block_hash: Filter by block hash
        execution_implementation: Filter by execution implementation (e.g., "geth", "nethermind")
        node_version: Filter by node version
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)
        limit: Maximum number of results
        offset: Offset for pagination
        order_by: Order by field

    Returns:
        List of execution block trace records
    """
    params: dict[str, Any] = {"pagination.limit": limit, "pagination.offset": offset}
    if node:
        params["node"] = node
    if block_number is not None:
        params["block_number"] = block_number
    if block_hash:
        params["block_hash"] = block_hash
    if execution_implementation:
        params["execution_implementation"] = execution_implementation
    if node_version:
        params["node_version"] = node_version
    if before:
        params["before"] = before
    if after:
        params["after"] = after
    if order_by:
        params["pagination.order_by"] = order_by

    resp = _api_get(network, "/execution/block_traces", params)
    return resp.get("execution_block_traces", [])


def count_execution_block_traces(
    network: str,
    node: str | None = None,
    block_number: int | None = None,
    block_hash: str | None = None,
    execution_implementation: str | None = None,
    node_version: str | None = None,
    before: str | None = None,
    after: str | None = None,
) -> int:
    """Count execution block traces matching filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        block_number: Filter by block number
        block_hash: Filter by block hash
        execution_implementation: Filter by execution implementation
        node_version: Filter by node version
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)

    Returns:
        Count of matching execution block traces
    """
    params: dict[str, Any] = {}
    if node:
        params["node"] = node
    if block_number is not None:
        params["block_number"] = block_number
    if block_hash:
        params["block_hash"] = block_hash
    if execution_implementation:
        params["execution_implementation"] = execution_implementation
    if node_version:
        params["node_version"] = node_version
    if before:
        params["before"] = before
    if after:
        params["after"] = after

    resp = _api_get(network, "/execution/block_traces/count", params)
    count = resp.get("count")
    return count if count is not None else 0


# Execution Bad Blocks


def list_execution_bad_blocks(
    network: str,
    node: str | None = None,
    block_number: int | None = None,
    block_hash: str | None = None,
    execution_implementation: str | None = None,
    node_version: str | None = None,
    block_extra_data: str | None = None,
    before: str | None = None,
    after: str | None = None,
    limit: int = 100,
    offset: int = 0,
    order_by: str = "",
) -> list[dict[str, Any]]:
    """List execution bad blocks with optional filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        block_number: Filter by block number
        block_hash: Filter by block hash
        execution_implementation: Filter by execution implementation
        node_version: Filter by node version
        block_extra_data: Filter by block extra data
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)
        limit: Maximum number of results
        offset: Offset for pagination
        order_by: Order by field

    Returns:
        List of execution bad block records
    """
    params: dict[str, Any] = {"pagination.limit": limit, "pagination.offset": offset}
    if node:
        params["node"] = node
    if block_number is not None:
        params["block_number"] = block_number
    if block_hash:
        params["block_hash"] = block_hash
    if execution_implementation:
        params["execution_implementation"] = execution_implementation
    if node_version:
        params["node_version"] = node_version
    if block_extra_data:
        params["block_extra_data"] = block_extra_data
    if before:
        params["before"] = before
    if after:
        params["after"] = after
    if order_by:
        params["pagination.order_by"] = order_by

    resp = _api_get(network, "/execution/bad_blocks", params)
    return resp.get("execution_bad_blocks", [])


def count_execution_bad_blocks(
    network: str,
    node: str | None = None,
    block_number: int | None = None,
    block_hash: str | None = None,
    execution_implementation: str | None = None,
    node_version: str | None = None,
    block_extra_data: str | None = None,
    before: str | None = None,
    after: str | None = None,
) -> int:
    """Count execution bad blocks matching filters.

    Args:
        network: Network name (e.g., "holesky", "mainnet")
        node: Filter by node name
        block_number: Filter by block number
        block_hash: Filter by block hash
        execution_implementation: Filter by execution implementation
        node_version: Filter by node version
        block_extra_data: Filter by block extra data
        before: Filter by fetched_at before timestamp (RFC3339)
        after: Filter by fetched_at after timestamp (RFC3339)

    Returns:
        Count of matching execution bad blocks
    """
    params: dict[str, Any] = {}
    if node:
        params["node"] = node
    if block_number is not None:
        params["block_number"] = block_number
    if block_hash:
        params["block_hash"] = block_hash
    if execution_implementation:
        params["execution_implementation"] = execution_implementation
    if node_version:
        params["node_version"] = node_version
    if block_extra_data:
        params["block_extra_data"] = block_extra_data
    if before:
        params["before"] = before
    if after:
        params["after"] = after

    resp = _api_get(network, "/execution/bad_blocks/count", params)
    count = resp.get("count")
    return count if count is not None else 0


# Deep links


def link_beacon_state(network: str, state_id: str) -> str:
    """Generate link to beacon state page."""
    return f"{_get_url(network)}/beacon/state/{state_id}"


def link_beacon_block(network: str, block_id: str) -> str:
    """Generate link to beacon block page."""
    return f"{_get_url(network)}/beacon/block/{block_id}"


def link_beacon_bad_block(network: str, block_id: str) -> str:
    """Generate link to beacon bad block page."""
    return f"{_get_url(network)}/beacon/bad_block/{block_id}"


def link_beacon_bad_blob(network: str, blob_id: str) -> str:
    """Generate link to beacon bad blob page."""
    return f"{_get_url(network)}/beacon/bad_blob/{blob_id}"


def link_execution_block_trace(network: str, trace_id: str) -> str:
    """Generate link to execution block trace page."""
    return f"{_get_url(network)}/execution/block_trace/{trace_id}"


def link_execution_bad_block(network: str, block_id: str) -> str:
    """Generate link to execution bad block page."""
    return f"{_get_url(network)}/execution/bad_block/{block_id}"
