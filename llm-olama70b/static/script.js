document.addEventListener('DOMContentLoaded', () => {
    const chatForm = document.getElementById('chat-form');
    const promptInput = document.getElementById('prompt-input');
    const chatLog = document.getElementById('chat-log');
    const sendBtn = document.getElementById('send-btn');

    // Auto-resize textarea
    promptInput.addEventListener('input', function() {
        this.style.height = 'auto';
        this.style.height = (this.scrollHeight) + 'px';
        if (this.value.trim() === '') {
            this.style.height = 'auto';
        }
    });

    // Handle Enter key (Shift+Enter for new line)
    promptInput.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            if (promptInput.value.trim() !== '') {
                chatForm.dispatchEvent(new Event('submit'));
            }
        }
    });

    chatForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const prompt = promptInput.value.trim();
        if (!prompt) return;

        // Reset input
        promptInput.value = '';
        promptInput.style.height = 'auto';
        
        // Append user message
        appendMessage('user', prompt);
        
        // Disable input & show loading
        setLoadingState(true);
        const typingIndicator = appendTypingIndicator();

        const selectedModel = document.getElementById('model-selector').value;

        try {
            // Kita memanggil API kita sendiri (path relatif /api/chat)
            const response = await fetch('/api/chat', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ 
                    prompt: prompt,
                    model: selectedModel
                })
            });

            if (!response.ok) {
                let errorMsg = 'Gagal menghubungi server';
                try {
                    const errData = await response.json();
                    if (errData.error) errorMsg = errData.error;
                } catch(e) {}
                throw new Error(errorMsg);
            }

            const data = await response.json();
            
            // Remove typing indicator and append AI response
            typingIndicator.remove();
            appendMessage('ai', data.response || 'Maaf, saya tidak dapat menghasilkan respon.');
            
        } catch (error) {
            typingIndicator.remove();
            appendMessage('ai', 'Error: ' + error.message);
        } finally {
            setLoadingState(false);
        }
    });

    function appendMessage(sender, text) {
        const messageDiv = document.createElement('div');
        messageDiv.classList.add('message', sender === 'user' ? 'user-message' : 'ai-message');
        
        const avatar = document.createElement('div');
        avatar.classList.add('avatar');
        avatar.textContent = sender === 'user' ? 'You' : 'AI';
        
        const bubble = document.createElement('div');
        bubble.classList.add('bubble');
        bubble.textContent = text;
        
        messageDiv.appendChild(avatar);
        messageDiv.appendChild(bubble);
        
        chatLog.appendChild(messageDiv);
        scrollToBottom();
    }

    function appendTypingIndicator() {
        const messageDiv = document.createElement('div');
        messageDiv.classList.add('message', 'ai-message');
        
        const avatar = document.createElement('div');
        avatar.classList.add('avatar');
        avatar.textContent = 'AI';
        
        const bubble = document.createElement('div');
        bubble.classList.add('bubble', 'typing-indicator');
        bubble.innerHTML = '<div class="dot"></div><div class="dot"></div><div class="dot"></div>';
        
        messageDiv.appendChild(avatar);
        messageDiv.appendChild(bubble);
        
        chatLog.appendChild(messageDiv);
        scrollToBottom();
        
        return messageDiv;
    }

    function setLoadingState(isLoading) {
        promptInput.disabled = isLoading;
        sendBtn.disabled = isLoading;
        if (!isLoading) {
            promptInput.focus();
        }
    }

    function scrollToBottom() {
        chatLog.scrollTop = chatLog.scrollHeight;
    }
});
