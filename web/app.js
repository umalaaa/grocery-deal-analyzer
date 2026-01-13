let currentLang = 'en';
let allFlyers = [];
let allDeals = [];
let stores = [];

document.addEventListener('DOMContentLoaded', () => {
    initLanguageToggle();
    initSearchForm();
    loadSummary();
    loadFlyers();
});

function initLanguageToggle() {
    const langBtns = document.querySelectorAll('.lang-btn');
    langBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            const lang = btn.dataset.lang;
            setLanguage(lang);
            langBtns.forEach(b => b.classList.remove('active'));
            btn.classList.add('active');
        });
    });
}

function setLanguage(lang) {
    currentLang = lang;
    document.querySelectorAll('[data-en][data-zh]').forEach(el => {
        const text = el.dataset[lang];
        if (text) {
            el.textContent = text;
        }
    });
    document.querySelectorAll('input[data-en], input[data-zh], button[data-en], button[data-zh]').forEach(el => {
        if (el.tagName.toLowerCase() === 'input') {
            if (el.dataset[lang]) {
                el.placeholder = el.dataset[lang];
            }
            return;
        }
        if (el.dataset[lang]) {
            el.textContent = el.dataset[lang];
        }
    });
    const addressInput = document.getElementById('address-input');
    const dealSearch = document.getElementById('deal-search');
    if (addressInput) {
        addressInput.placeholder = lang === 'en' 
            ? 'Enter your address...' 
            : '输入您的地址...';
    }
    if (dealSearch) {
        dealSearch.placeholder = lang === 'en'
            ? 'Search products...'
            : '搜索产品...';
    }
}

function initSearchForm() {
    const form = document.getElementById('search-form');
    const searchBtn = document.getElementById('search-btn');
    
    form.addEventListener('submit', async (e) => {
        e.preventDefault();
        const address = document.getElementById('address-input').value.trim();
        if (!address) return;
        
        searchBtn.disabled = true;
        searchBtn.textContent = currentLang === 'en' ? 'Searching...' : '搜索中...';
        
        try {
            const response = await fetch(`/api/nearest?address=${encodeURIComponent(address)}`);
            if (!response.ok) throw new Error('Search failed');
            
            const data = await response.json();
            displayNearestResult(data);
        } catch (error) {
            const resultDiv = document.getElementById('search-result');
            resultDiv.classList.remove('hidden');
            resultDiv.innerHTML = `
                <div class="result-card">
                    <h3>${currentLang === 'en' ? 'Error' : '错误'}</h3>
                    <p>${currentLang === 'en' ? 'Failed to find nearest flyer' : '查找最近传单失败'}</p>
                </div>
            `;
        } finally {
            searchBtn.disabled = false;
            searchBtn.textContent = currentLang === 'en' ? 'Search' : '搜索';
        }
    });
}

function displayNearestResult(data) {
    const resultDiv = document.getElementById('search-result');
    resultDiv.classList.remove('hidden');
    
    const storeEl = document.getElementById('nearest-store');
    const distanceEl = document.getElementById('nearest-distance');
    const linkEl = document.getElementById('nearest-link');
    
    if (data.store) {
        storeEl.textContent = data.store;
        distanceEl.textContent = data.distance ? `${data.distance.toFixed(2)} km` : '-';
        linkEl.href = data.flyer_url || '#';
        linkEl.textContent = currentLang === 'en' ? 'View Flyer' : '查看传单';
    } else {
        storeEl.textContent = '-';
        distanceEl.textContent = '-';
        linkEl.href = '#';
    }
}

async function loadSummary() {
    const loadingEl = document.getElementById('loading-summary');
    const errorEl = document.getElementById('summary-error');
    const contentEl = document.getElementById('summary-content');
    
    loadingEl.classList.remove('hidden');
    errorEl.classList.add('hidden');
    
    try {
        const response = await fetch('/api/summary');
        if (!response.ok) throw new Error('Failed to load summary');
        
        const data = await response.json();
        displaySummary(data);
    } catch (error) {
        console.error('Error loading summary:', error);
        errorEl.textContent = currentLang === 'en' 
            ? 'Failed to load summary data' 
            : '加载概览数据失败';
        errorEl.classList.remove('hidden');
    } finally {
        loadingEl.classList.add('hidden');
    }
}

function displaySummary(data) {
    const contentEl = document.getElementById('summary-content');
    
    const totalDeals = data.total_deals || 0;
    const storeCount = data.store_count || 0;
    const avgPrice = data.avg_price || 0;
    const topCategories = data.top_categories || [];
    
    contentEl.innerHTML = `
        <div class="summary-card">
            <h3>${currentLang === 'en' ? 'Total Deals' : '总优惠数'}</h3>
            <div class="stat">${totalDeals}</div>
            <div class="label">${currentLang === 'en' ? 'across all stores' : '所有商店合计'}</div>
        </div>
        <div class="summary-card">
            <h3>${currentLang === 'en' ? 'Stores' : '商店数'}</h3>
            <div class="stat">${storeCount}</div>
            <div class="label">${currentLang === 'en' ? 'tracked weekly' : '每周跟踪'}</div>
        </div>
        <div class="summary-card">
            <h3>${currentLang === 'en' ? 'Avg Price' : '平均价格'}</h3>
            <div class="stat">$${avgPrice.toFixed(2)}</div>
            <div class="label">${currentLang === 'en' ? 'per deal' : '每笔优惠'}</div>
        </div>
        <div class="summary-card">
            <h3>${currentLang === 'en' ? 'Top Category' : '热门类别'}</h3>
            <div class="stat">${topCategories[0] || '-'}</div>
            <div class="label">${currentLang === 'en' ? 'most deals' : '优惠最多'}</div>
        </div>
    `;
    
    document.getElementById('last-updated').textContent = data.last_updated 
        ? new Date(data.last_updated).toLocaleString()
        : '-';
}

async function loadFlyers() {
    const loadingEl = document.getElementById('loading-deals');
    const errorEl = document.getElementById('deals-error');
    
    loadingEl.classList.remove('hidden');
    errorEl.classList.add('hidden');
    
    try {
        const response = await fetch('/api/flyers');
        if (!response.ok) throw new Error('Failed to load flyers');
        
        const data = await response.json();
        allFlyers = data.flyers || [];
        allDeals = extractDeals(allFlyers);
        stores = extractStores(allFlyers);
        
        populateStoreFilter();
        displayDeals(allDeals);
    } catch (error) {
        console.error('Error loading flyers:', error);
        errorEl.textContent = currentLang === 'en' 
            ? 'Failed to load deals data' 
            : '加载优惠数据失败';
        errorEl.classList.remove('hidden');
    } finally {
        loadingEl.classList.add('hidden');
    }
}

function extractDeals(flyers) {
    const deals = [];
    flyers.forEach(flyer => {
        if (flyer.deals) {
            flyer.deals.forEach(deal => {
                deals.push({
                    ...deal,
                    store: flyer.store,
                    flyer_url: flyer.flyer_url
                });
            });
        }
    });
    return deals.sort((a, b) => a.price - b.price);
}

function extractStores(flyers) {
    const storeSet = new Set();
    flyers.forEach(flyer => {
        if (flyer.store) {
            storeSet.add(flyer.store);
        }
    });
    return Array.from(storeSet).sort();
}

function populateStoreFilter() {
    const filter = document.getElementById('store-filter');
    filter.innerHTML = `
        <option value="all" data-en="All Stores" data-zh="所有商店">
            ${currentLang === 'en' ? 'All Stores' : '所有商店'}
        </option>
    `;
    stores.forEach(store => {
        const option = document.createElement('option');
        option.value = store;
        option.textContent = store;
        filter.appendChild(option);
    });
}

function displayDeals(deals) {
    const tbody = document.getElementById('deals-tbody');
    const noDealsEl = document.getElementById('no-deals');
    
    if (deals.length === 0) {
        tbody.innerHTML = '';
        noDealsEl.classList.remove('hidden');
        return;
    }
    
    noDealsEl.classList.add('hidden');
    
    tbody.innerHTML = deals.map(deal => {
        const productName = deal.product?.name || deal.name || '-';
        const categoryName = deal.product?.category || deal.category || '';
        const unit = deal.product?.unit || deal.unit || '';
        const price = deal.price || 0;
        const store = deal.store || '-';
        const validTo = deal.valid_to 
            ? new Date(deal.valid_to).toLocaleDateString()
            : '-';
        const validFrom = deal.valid_from
            ? new Date(deal.valid_from).toLocaleDateString()
            : '';
        
        return `
            <tr>
                <td>
                    <strong>${productName}</strong>
                    ${categoryName ? `<br><span style="color:var(--text-medium);font-size:0.85rem;">${categoryName}</span>` : ''}
                    ${unit ? `<br><span style="color:var(--text-light);font-size:0.8rem;">${unit}</span>` : ''}
                </td>
                <td>${store}</td>
                <td>$${price.toFixed(2)}</td>
                <td>${validTo}</td>
            </tr>
        `;
    }).join('');
}

document.getElementById('store-filter').addEventListener('change', filterDeals);
document.getElementById('deal-search').addEventListener('input', filterDeals);

function filterDeals() {
    const storeFilter = document.getElementById('store-filter').value;
    const searchTerm = document.getElementById('deal-search').value.toLowerCase().trim();
    
    let filteredDeals = allDeals;
    
    if (storeFilter !== 'all') {
        filteredDeals = filteredDeals.filter(deal => deal.store === storeFilter);
    }
    
    if (searchTerm) {
        filteredDeals = filteredDeals.filter(deal => {
            const productName = deal.product?.name?.toLowerCase() || deal.name?.toLowerCase() || '';
            const categoryName = deal.product?.category?.toLowerCase() || deal.category?.toLowerCase() || '';
            const store = deal.store?.toLowerCase() || '';
            
            return productName.includes(searchTerm) || 
                   categoryName.includes(searchTerm) || 
                   store.includes(searchTerm);
        });
    }
    
    displayDeals(filteredDeals);
}
