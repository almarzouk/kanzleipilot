from functools import lru_cache

from pydantic import Field, SecretStr
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    """Configuration from the environment (and ../.env for local development)."""

    model_config = SettingsConfigDict(env_file=("../.env", ".env"), extra="ignore")

    api_base_url: str = "http://127.0.0.1:8088"
    internal_token: SecretStr = SecretStr("")
    llm_provider: str = Field(default="mock", pattern="^(mock|openai)$")
    openai_api_key: SecretStr = SecretStr("")
    openai_model: str = "gpt-5-mini"
    # USD per million tokens; used for cost logging and the local hard cap.
    openai_price_in: float = 0.25
    openai_price_out: float = 2.00
    # Hard cap enforced inside this service, in addition to the firm budget in Go.
    llm_daily_budget_cents: int = 200
    worker_enabled: bool = True
    worker_poll_seconds: float = 2.0
    worker_name: str = "ai-1"


@lru_cache
def get_settings() -> Settings:
    return Settings()
