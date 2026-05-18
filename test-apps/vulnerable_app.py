"""
Vulnerable Flask Application #1 - Command Injection, SQL Injection, Template Injection
This is an intentionally vulnerable app for security research and testing.
DO NOT USE IN PRODUCTION
"""

from flask import Flask, request, render_template_string
import os
import sqlite3
import pickle
import subprocess

app = Flask(__name__)

@app.route('/execute', methods=['GET', 'POST'])
def execute_command():
    """
    VULNERABILITY: Command Injection (CWE-78)
    User input is directly concatenated into os.system()
    """
    if request.method == 'POST':
        user_input = request.form.get('cmd', '')
        # VULNERABLE: Direct command injection
        result = os.system("echo " + user_input)
        return f"Command executed with result: {result}"
    return '''
    <form method="post">
        <input type="text" name="cmd" placeholder="Enter command">
        <button type="submit">Execute</button>
    </form>
    '''


@app.route('/search', methods=['GET'])
def search_database():
    """
    VULNERABILITY: SQL Injection (CWE-89)
    User input is concatenated directly into SQL query
    """
    query = request.args.get('q', '')
    
    # VULNERABLE: SQL string concatenation
    sql = "SELECT * FROM users WHERE name = '" + query + "'"
    
    conn = sqlite3.connect(':memory:')
    cursor = conn.cursor()
    try:
        cursor.execute(sql)
        results = cursor.fetchall()
    except Exception as e:
        results = str(e)
    
    return f"Results: {results}"


@app.route('/render', methods=['GET', 'POST'])
def render_user_template():
    """
    VULNERABILITY: Template Injection (CWE-1336)
    User input is directly rendered as Jinja2 template
    """
    if request.method == 'POST':
        user_template = request.form.get('template', 'Hello World')
        # VULNERABLE: Template injection
        return render_template_string(user_template)
    
    return '''
    <form method="post">
        <textarea name="template" placeholder="Enter template">Hello {{ name }}</textarea>
        <button type="submit">Render</button>
    </form>
    '''


@app.route('/deserialize', methods=['POST'])
def deserialize_data():
    """
    VULNERABILITY: Unsafe Deserialization (CWE-502)
    Pickle is used on untrusted data without validation
    """
    data = request.files.get('data')
    if data:
        # VULNERABLE: pickle.loads() on untrusted data
        try:
            obj = pickle.loads(data.read())
            return f"Deserialized: {obj}"
        except Exception as e:
            return f"Error: {e}"
    return "Upload pickle file"


@app.route('/subprocess', methods=['GET'])
def subprocess_call():
    """
    VULNERABILITY: Code Injection via subprocess (CWE-78)
    Subprocess is called with shell=True and user input
    """
    filename = request.args.get('file', 'test.txt')
    
    # VULNERABLE: shell=True with user input
    result = subprocess.run(f"cat {filename}", shell=True, capture_output=True, text=True)
    return f"<pre>{result.stdout}</pre>"


@app.route('/path_traversal', methods=['GET'])
def path_traversal():
    """
    VULNERABILITY: Path Traversal (CWE-22)
    User input is not validated before file access
    """
    filepath = request.args.get('file', '')
    
    # VULNERABLE: Direct path without validation
    try:
        with open(filepath, 'r') as f:
            content = f.read()
        return f"<pre>{content}</pre>"
    except FileNotFoundError:
        return "File not found"


@app.route('/redirect', methods=['GET'])
def open_redirect():
    """
    VULNERABILITY: Open Redirect (CWE-601)
    User-controlled URL is used for redirect
    """
    url = request.args.get('url', 'https://example.com')
    return f"<script>window.location='{url}'</script>"


if __name__ == '__main__':
    app.run(debug=True)
