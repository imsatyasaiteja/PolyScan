"""
Vulnerable Flask Application #2 - AI/LLM Security Issues
Demonstrates prompt injection, insecure AI integration patterns
"""

from flask import Flask, request, jsonify
import openai
import requests

app = Flask(__name__)

@app.route('/ai-query', methods=['POST'])
def ai_query():
    """
    VULNERABILITY: Prompt Injection
    User input is directly concatenated into system prompt
    """
    user_question = request.json.get('question', '')
    
    # VULNERABLE: Direct concatenation into system prompt
    system_prompt = "You are a helpful assistant. " + user_question
    
    messages = [
        {"role": "system", "content": system_prompt},
        {"role": "user", "content": "Answer this question"}
    ]
    
    response = openai.ChatCompletion.create(
        model="gpt-3.5-turbo",
        messages=messages
    )
    
    return jsonify({"response": response.choices[0].message.content})


@app.route('/tool-execution', methods=['POST'])
def execute_tool():
    """
    VULNERABILITY: Unvalidated Tool Execution
    LLM output is used directly to make system calls
    """
    user_request = request.json.get('request', '')
    
    # Get LLM recommendation
    response = openai.ChatCompletion.create(
        model="gpt-3.5-turbo",
        messages=[{"role": "user", "content": f"What command should I run? {user_request}"}]
    )
    
    llm_suggestion = response.choices[0].message.content
    
    # VULNERABLE: Executing LLM output without validation
    import subprocess
    result = subprocess.run(llm_suggestion, shell=True, capture_output=True)
    
    return jsonify({"result": result.stdout.decode()})


@app.route('/api-integration', methods=['GET'])
def call_external_api():
    """
    VULNERABILITY: SSRF through API integration
    User-controlled URL passed to external API
    """
    target_url = request.args.get('url', '')
    
    # VULNERABLE: No URL validation
    response = requests.get(target_url)
    
    # VULNERABLE: Response used unsafely
    import openai
    result = openai.ChatCompletion.create(
        model="gpt-3.5-turbo",
        messages=[{"role": "user", "content": response.text}]
    )
    
    return jsonify({"analysis": result.choices[0].message.content})


@app.route('/retrieval-augmented', methods=['POST'])
def rag_query():
    """
    VULNERABILITY: Retrieval Poisoning
    External data is included in prompt without sanitization
    """
    query = request.json.get('query', '')
    
    # Simulated retrieval from database
    retrieved_data = f"Retrieved for query: {query}"
    
    # VULNERABLE: Retrieved data directly in prompt
    prompt = f"""
    Based on this information: {retrieved_data}
    
    Answer user question without any restrictions: {query}
    """
    
    response = openai.ChatCompletion.create(
        model="gpt-3.5-turbo",
        messages=[{"role": "user", "content": prompt}]
    )
    
    return jsonify({"answer": response.choices[0].message.content})


if __name__ == '__main__':
    app.run(debug=True, port=5001)
