
import os
"""
LangGraph + SGLang Integration Demo

This script demonstrates how to configure LangGraph (Client) to talk to SGLang (Server).
Pre-requisite:
    You must have SGLang server running.
    Terminal 1 (Server): 
    $ python -m sglang.launch_server --model-path meta-llama/Llama-2-7b-chat-hf --port 30000
"""

from langchain_openai import ChatOpenAI
from langchain_core.messages import HumanMessage, SystemMessage

def run_langgraph_with_sglang():
    print(">>> Initializing LangGraph LLM Client pointing to SGLang...")
    
    # CRITICAL CONFIGURATION:
    # 1. base_url: Point to your SGLang server (default port 30000)
    # 2. api_key: SGLang is usually open, use "EMPTY"
    llm = ChatOpenAI(
        model="meta-llama/Llama-2-7b-chat-hf",
        openai_api_key="EMPTY",
        openai_api_base="http://localhost:30000/v1",  # <--- THIS IS THE KEY CHANGE
        max_tokens=128,
        temperature=0.7
    )

    # Now you use it exactly like standard OpenAI
    messages = [
        SystemMessage(content="You are a helpful AI infrastructure assistant."),
        HumanMessage(content="Explain why SGLang is faster than standard serving?")
    ]

    print(">>> Sending request to SGLang server...")
    response = llm.invoke(messages)
    
    print("\n>>> Response from SGLang:")
    print(response.content)

if __name__ == "__main__":
    # In a real scheduling environment, we would check if the service is up
    # host = os.getenv("SGLANG_HOST", "localhost")
    run_langgraph_with_sglang()
