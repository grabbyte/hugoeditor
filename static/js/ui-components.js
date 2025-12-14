// UI Components - 提供更好的用户体验组件
// Claude Prompt: 创建统一的UI组件库，替代原生alert/confirm，提供更好的用户体验

window.UIComponents = window.UIComponents || {};

// Toast 提示组件
UIComponents.toast = {
    show: function(message, type = 'info', duration = 3000) {
        // 创建 toast 容器（如果不存在）
        let container = document.getElementById('toast-container');
        if (!container) {
            container = document.createElement('div');
            container.id = 'toast-container';
            container.style.cssText = `
                position: fixed;
                top: 20px;
                right: 20px;
                z-index: 9999;
                max-width: 350px;
            `;
            document.body.appendChild(container);
        }

        // 创建 toast 元素
        const toast = document.createElement('div');
        const toastId = 'toast-' + Date.now();
        toast.id = toastId;
        
        // 根据类型设置样式
        const typeColors = {
            'success': 'bg-success',
            'error': 'bg-danger',
            'warning': 'bg-warning',
            'info': 'bg-info'
        };
        
        const typeIcons = {
            'success': 'bi-check-circle',
            'error': 'bi-exclamation-triangle',
            'warning': 'bi-exclamation-circle',
            'info': 'bi-info-circle'
        };

        toast.className = 'toast show mb-2';
        toast.innerHTML = `
            <div class="toast-header ${typeColors[type]} text-white">
                <i class="bi ${typeIcons[type]} me-2"></i>
                <strong class="me-auto">${type.charAt(0).toUpperCase() + type.slice(1)}</strong>
                <button type="button" class="btn-close btn-close-white" onclick="UIComponents.toast.hide('${toastId}')"></button>
            </div>
            <div class="toast-body">
                ${message}
            </div>
        `;

        container.appendChild(toast);

        // 自动隐藏
        if (duration > 0) {
            setTimeout(() => {
                UIComponents.toast.hide(toastId);
            }, duration);
        }

        return toastId;
    },

    hide: function(toastId) {
        const toast = document.getElementById(toastId);
        if (toast) {
            toast.classList.add('fade');
            setTimeout(() => {
                if (toast.parentNode) {
                    toast.parentNode.removeChild(toast);
                }
            }, 150);
        }
    },

    success: function(message, duration = 3000) {
        return this.show(message, 'success', duration);
    },

    error: function(message, duration = 5000) {
        return this.show(message, 'error', duration);
    },

    warning: function(message, duration = 4000) {
        return this.show(message, 'warning', duration);
    },

    info: function(message, duration = 3000) {
        return this.show(message, 'info', duration);
    }
};

// 确认对话框组件
UIComponents.confirm = function(options) {
    const defaults = {
        title: '确认操作',
        message: '您确定要执行此操作吗？',
        confirmText: '确认',
        cancelText: '取消',
        confirmClass: 'btn-danger',
        onConfirm: null,
        onCancel: null
    };

    const config = { ...defaults, ...options };

    return new Promise((resolve) => {
        // 创建模态框HTML
        const modalId = 'confirm-modal-' + Date.now();
        const modalHtml = `
            <div class="modal fade" id="${modalId}" tabindex="-1" aria-hidden="true">
                <div class="modal-dialog modal-dialog-centered">
                    <div class="modal-content">
                        <div class="modal-header">
                            <h5 class="modal-title">
                                <i class="bi bi-question-circle me-2"></i>
                                ${config.title}
                            </h5>
                            <button type="button" class="btn-close" data-bs-dismiss="modal"></button>
                        </div>
                        <div class="modal-body">
                            <p class="mb-0">${config.message}</p>
                        </div>
                        <div class="modal-footer">
                            <button type="button" class="btn btn-secondary" data-bs-dismiss="modal">
                                <i class="bi bi-x-circle me-1"></i>
                                ${config.cancelText}
                            </button>
                            <button type="button" class="btn ${config.confirmClass}" id="confirm-btn-${modalId}">
                                <i class="bi bi-check-circle me-1"></i>
                                ${config.confirmText}
                            </button>
                        </div>
                    </div>
                </div>
            </div>
        `;

        // 添加到页面
        document.body.insertAdjacentHTML('beforeend', modalHtml);
        
        const modal = document.getElementById(modalId);
        const confirmBtn = document.getElementById(`confirm-btn-${modalId}`);
        
        // 显示模态框
        const bootstrapModal = new bootstrap.Modal(modal);
        bootstrapModal.show();

        // 绑定事件
        confirmBtn.addEventListener('click', () => {
            bootstrapModal.hide();
            if (config.onConfirm) config.onConfirm();
            resolve(true);
        });

        // 模态框隐藏时清理DOM
        modal.addEventListener('hidden.bs.modal', () => {
            if (modal.parentNode) {
                modal.parentNode.removeChild(modal);
            }
            if (!confirmBtn.clicked) {
                if (config.onCancel) config.onCancel();
                resolve(false);
            }
        });

        confirmBtn.addEventListener('click', () => {
            confirmBtn.clicked = true;
        });
    });
};

// 加载指示器组件
UIComponents.loading = {
    show: function(message = '加载中...') {
        // 移除现有的加载指示器
        this.hide();

        const loadingHtml = `
            <div id="loading-overlay" class="position-fixed top-0 start-0 w-100 h-100 d-flex align-items-center justify-content-center" 
                 style="background: rgba(0,0,0,0.5); z-index: 10000;">
                <div class="card">
                    <div class="card-body text-center">
                        <div class="spinner-border text-primary mb-3" role="status">
                            <span class="visually-hidden">Loading...</span>
                        </div>
                        <div>${message}</div>
                    </div>
                </div>
            </div>
        `;

        document.body.insertAdjacentHTML('beforeend', loadingHtml);
    },

    hide: function() {
        const overlay = document.getElementById('loading-overlay');
        if (overlay) {
            overlay.parentNode.removeChild(overlay);
        }
    }
};

// 进度条组件
UIComponents.progress = {
    show: function(options = {}) {
        const defaults = {
            title: '处理中...',
            progress: 0,
            showCancel: false,
            onCancel: null
        };

        const config = { ...defaults, ...options };
        
        // 移除现有的进度框
        this.hide();

        const progressId = 'progress-modal-' + Date.now();
        const progressHtml = `
            <div class="modal fade" id="${progressId}" tabindex="-1" data-bs-backdrop="static" data-bs-keyboard="false">
                <div class="modal-dialog modal-dialog-centered">
                    <div class="modal-content">
                        <div class="modal-header">
                            <h5 class="modal-title">
                                <i class="bi bi-arrow-repeat spinner-border-sm me-2"></i>
                                ${config.title}
                            </h5>
                        </div>
                        <div class="modal-body">
                            <div class="progress mb-3">
                                <div class="progress-bar" id="progress-bar-${progressId}" 
                                     role="progressbar" style="width: ${config.progress}%">
                                    ${config.progress}%
                                </div>
                            </div>
                            <div id="progress-message-${progressId}" class="text-muted"></div>
                        </div>
                        ${config.showCancel ? `
                        <div class="modal-footer">
                            <button type="button" class="btn btn-secondary" onclick="UIComponents.progress.cancel('${progressId}')">
                                <i class="bi bi-x-circle me-1"></i>
                                取消
                            </button>
                        </div>
                        ` : ''}
                    </div>
                </div>
            </div>
        `;

        document.body.insertAdjacentHTML('beforeend', progressHtml);
        
        const modal = document.getElementById(progressId);
        const bootstrapModal = new bootstrap.Modal(modal);
        bootstrapModal.show();

        // 保存引用以便后续操作
        this.currentModal = {
            id: progressId,
            modal: bootstrapModal,
            onCancel: config.onCancel
        };

        return progressId;
    },

    update: function(progress, message = '') {
        if (!this.currentModal) return;

        const progressBar = document.getElementById(`progress-bar-${this.currentModal.id}`);
        const messageDiv = document.getElementById(`progress-message-${this.currentModal.id}`);

        if (progressBar) {
            progressBar.style.width = progress + '%';
            progressBar.textContent = progress + '%';
        }

        if (messageDiv && message) {
            messageDiv.textContent = message;
        }
    },

    hide: function() {
        if (this.currentModal) {
            this.currentModal.modal.hide();
            const modal = document.getElementById(this.currentModal.id);
            if (modal) {
                setTimeout(() => {
                    if (modal.parentNode) {
                        modal.parentNode.removeChild(modal);
                    }
                }, 300);
            }
            this.currentModal = null;
        }
    },

    cancel: function(progressId) {
        if (this.currentModal && this.currentModal.id === progressId) {
            if (this.currentModal.onCancel) {
                this.currentModal.onCancel();
            }
            this.hide();
        }
    }
};

// 替代原生alert的函数
window.showAlert = function(message, type = 'info') {
    UIComponents.toast.show(message, type);
};

// 替代原生confirm的函数  
window.showConfirm = function(message, title = '确认操作') {
    return UIComponents.confirm({
        title: title,
        message: message
    });
};

// 页面加载完成后初始化
document.addEventListener('DOMContentLoaded', function() {
    // 可以在这里添加任何初始化逻辑
    console.log('UI Components loaded successfully');
});