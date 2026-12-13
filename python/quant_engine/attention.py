"""Scaled Dot-Product Attention layer for order-book flow sequence modeling."""

from __future__ import annotations

import math

import torch
import torch.nn as nn
import torch.nn.functional as F


class ScaledDotProductAttention(nn.Module):
    """Computes scaled dot-product attention optimized for batched tensor ops."""

    def __init__(self, d_model: int, dropout_p: float = 0.1) -> None:
        super().__init__()
        self.scale = math.sqrt(d_model)
        self.dropout = nn.Dropout(p=dropout_p)

    def forward(
        self,
        query: torch.Tensor,
        key: torch.Tensor,
        value: torch.Tensor,
        mask: torch.Tensor | None = None,
    ) -> torch.Tensor:
        scores = torch.matmul(query, key.transpose(-2, -1)) / self.scale
        if mask is not None:
            scores = scores.masked_fill(mask == 0, float("-inf"))
        attention_weights = self.dropout(F.softmax(scores, dim=-1))
        return torch.matmul(attention_weights, value)
