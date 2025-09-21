class PackCalculatorUI {
    constructor() {
        this.packSizesContainer = document.getElementById('pack-sizes-container');
        this.errorMessage = document.getElementById('error-message');
        this.loading = document.getElementById('loading');
        this.resultsSection = document.getElementById('results-section');

        this.initializeEventListeners();
        this.loadCurrentPackSizes();
    }

    initializeEventListeners() {
        // Add pack size button
        document.getElementById('add-pack-size').addEventListener('click', () => {
            this.addPackSizeInput();
        });

        // Update pack sizes button
        document.getElementById('update-pack-sizes').addEventListener('click', () => {
            this.updatePackSizes();
        });

        // Calculate button
        document.getElementById('calculate').addEventListener('click', () => {
            this.calculatePacks();
        });

        // Enter key on quantity input
        document.getElementById('order-quantity').addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                this.calculatePacks();
            }
        });
    }

    async loadCurrentPackSizes() {
        try {
            const response = await fetch('/api/pack-sizes');
            const data = await response.json();

            this.renderPackSizes(data.pack_sizes);
        } catch (error) {
            this.showError('Failed to load current pack sizes: ' + error.message);
        }
    }

    renderPackSizes(packSizes) {
        this.packSizesContainer.innerHTML = '';

        packSizes.forEach(size => {
            this.addPackSizeInput(size);
        });

        // Add one empty input for adding new sizes
        this.addPackSizeInput();
    }

    addPackSizeInput(value = '') {
        const div = document.createElement('div');
        div.className = 'pack-size-input';

        div.innerHTML = `
            <input type="number" min="1" placeholder="Enter pack size" value="${value}">
            <button type="button" class="remove-pack-size">Remove</button>
        `;

        const removeButton = div.querySelector('.remove-pack-size');
        removeButton.addEventListener('click', () => {
            div.remove();
        });

        this.packSizesContainer.appendChild(div);
    }

    async updatePackSizes() {
        const inputs = this.packSizesContainer.querySelectorAll('input[type="number"]');
        const packSizes = [];

        inputs.forEach(input => {
            const value = parseInt(input.value);
            if (value && value > 0) {
                packSizes.push(value);
            }
        });

        if (packSizes.length === 0) {
            this.showError('Please enter at least one valid pack size');
            return;
        }

        try {
            this.showLoading(true);

            const response = await fetch('/api/pack-sizes', {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ pack_sizes: packSizes })
            });

            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.message || data.error || 'Failed to update pack sizes');
            }

            this.hideError();
            this.renderPackSizes(data.pack_sizes);
            this.showSuccess('Pack sizes updated successfully!');

        } catch (error) {
            this.showError('Failed to update pack sizes: ' + error.message);
        } finally {
            this.showLoading(false);
        }
    }

    async calculatePacks() {
        const quantityInput = document.getElementById('order-quantity');
        const quantity = parseInt(quantityInput.value);

        if (!quantity || quantity < 0) {
            this.showError('Please enter a valid quantity (non-negative number)');
            return;
        }

        try {
            this.showLoading(true);
            this.hideResults();

            const response = await fetch('/api/calculate', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({ order_quantity: quantity })
            });

            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.message || data.error || 'Failed to calculate packs');
            }

            this.hideError();
            this.displayResults(data);

        } catch (error) {
            this.showError('Failed to calculate packs: ' + error.message);
        } finally {
            this.showLoading(false);
        }
    }

    displayResults(data) {
        document.getElementById('result-order-quantity').textContent = data.order_quantity;
        document.getElementById('result-total-items').textContent = data.total_items;
        document.getElementById('result-total-packs').textContent = data.total_packs;

        const tbody = document.getElementById('results-body');
        tbody.innerHTML = '';

        if (data.packs && data.packs.length > 0) {
            data.packs.forEach(pack => {
                const row = document.createElement('tr');
                row.innerHTML = `
                    <td>${pack.pack_size}</td>
                    <td>${pack.quantity}</td>
                `;
                tbody.appendChild(row);
            });
        } else {
            const row = document.createElement('tr');
            row.innerHTML = '<td colspan="2" style="text-align: center; color: #666;">No packs needed</td>';
            tbody.appendChild(row);
        }

        this.showResults();
    }

    showResults() {
        this.resultsSection.classList.remove('hidden');
    }

    hideResults() {
        this.resultsSection.classList.add('hidden');
    }

    showError(message) {
        this.errorMessage.textContent = message;
        this.errorMessage.classList.remove('hidden');
        setTimeout(() => {
            this.hideError();
        }, 5000);
    }

    hideError() {
        this.errorMessage.classList.add('hidden');
    }

    showSuccess(message) {
        // Create temporary success message
        const successDiv = document.createElement('div');
        successDiv.className = 'success';
        successDiv.style.cssText = `
            background: #e8f5e8;
            color: #2e7d32;
            padding: 15px;
            border-radius: 4px;
            margin: 20px 0;
            border-left: 4px solid #4CAF50;
        `;
        successDiv.textContent = message;

        this.errorMessage.parentNode.insertBefore(successDiv, this.errorMessage.nextSibling);

        setTimeout(() => {
            successDiv.remove();
        }, 3000);
    }

    showLoading(show) {
        if (show) {
            this.loading.classList.remove('hidden');
        } else {
            this.loading.classList.add('hidden');
        }
    }
}

// Initialize the UI when the page loads
document.addEventListener('DOMContentLoaded', () => {
    new PackCalculatorUI();
});