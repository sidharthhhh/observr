import { NestFactory } from '@nestjs/core';
import { Module, Controller, Get, Post, Param } from '@nestjs/common';
import { APP_INTERCEPTOR } from '@nestjs/core';
import { ObserverClient, ObserverInterceptor } from '@observer/nodejs-sdk';

// Create Observer client
const observer = new ObserverClient({
    ingestUrl: 'http://localhost:8080',
    apiKey: 'dev_api_key_insecure_change_in_production',
    serviceName: 'nestjs-example',
    environment: 'development',
});

// Controller
@Controller()
class AppController {
    @Get()
    getHello() {
        return { message: 'Hello from NestJS with Observer!' };
    }

    @Get('users/:id')
    getUser(@Param('id') id: string) {
        return { userId: id };
    }

    @Get('error')
    getError() {
        throw new Error('Something went wrong');
    }

    @Post('users')
    createUser() {
        return { message: 'User created' };
    }
}

// Module
@Module({
    controllers: [AppController],
    providers: [
        {
            provide: APP_INTERCEPTOR,
            useValue: new ObserverInterceptor(observer),
        },
    ],
})
class AppModule { }

// Bootstrap
async function bootstrap() {
    const app = await NestFactory.create(AppModule);

    await app.listen(3002);
    console.log('NestJS server listening on port 3002');
    console.log('Try: http://localhost:3002');
    console.log('Try: http://localhost:3002/users/123');

    // Graceful shutdown
    process.on('SIGTERM', async () => {
        console.log('SIGTERM received, closing observer...');
        await observer.close();
        await app.close();
        process.exit(0);
    });
}

bootstrap();
