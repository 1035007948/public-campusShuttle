FROM php:8.5-cli-bookworm

WORKDIR /app

ENV COMPOSER_ALLOW_SUPERUSER=1 \
    COMPOSER_NO_INTERACTION=1

ARG RL_INSTALL_DEPS=0

RUN if [ -f /etc/apt/sources.list.d/debian.sources ]; then sed -i 's/deb.debian.org/mirrors.ustc.edu.cn/g' /etc/apt/sources.list.d/debian.sources && sed -i 's/security.debian.org/mirrors.ustc.edu.cn/g' /etc/apt/sources.list.d/debian.sources; fi \
    && if [ -f /etc/apt/sources.list ]; then sed -i 's/deb.debian.org/mirrors.ustc.edu.cn/g' /etc/apt/sources.list && sed -i 's/security.debian.org/mirrors.ustc.edu.cn/g' /etc/apt/sources.list; fi \
    && apt-get update \
    && apt-get install -y --no-install-recommends \
        ca-certificates \
        curl \
        git \
        unzip \
        libicu-dev \
    && docker-php-ext-install bcmath intl \
    && rm -rf /var/lib/apt/lists/*

COPY --from=composer:2 /usr/bin/composer /usr/bin/composer
COPY . /app

RUN cp .env.example .env 2>/dev/null || true \
    && if [ "$RL_INSTALL_DEPS" = "1" ]; then composer config -g repo.packagist composer https://mirrors.aliyun.com/composer/ && composer install --no-scripts --prefer-dist --no-progress --optimize-autoloader; else composer validate --no-check-publish --no-check-lock || true; fi

RUN git init \
    && git config user.email "rl-scaring@example.local" \
    && git config user.name "RL Scaring Baseline" \
    && printf '\n# RL automation helper files\nDockerfile\nssh_plugin/\n*.patch\n' >> .git/info/exclude \
    && git add -A \
    && git commit -m "baseline"

CMD ["bash"]
